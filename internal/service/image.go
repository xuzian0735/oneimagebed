package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"time"

	"github.com/gabriel-vasile/mimetype"
	"github.com/google/uuid"
	"github.com/onedrive-image-hosting/internal/db"
	"github.com/onedrive-image-hosting/internal/model"
	"github.com/onedrive-image-hosting/internal/onedrive"
)

var (
	ErrImageNotFound         = errors.New("image not found")
	ErrNotOwner              = errors.New("not the owner of this image")
	ErrStorageExceeded       = errors.New("storage quota exceeded")
	ErrFileTypeNotAllowed    = errors.New("file type not allowed")
	ErrOneDriveNotConfigured = errors.New("OneDrive is not configured")
)

// ImageService handles image upload and management.
type ImageService struct {
	settingService *SettingService
	userService    *UserService
	siteURL        string
}

// NewImageService creates a new ImageService.
func NewImageService(settingService *SettingService, userService *UserService, siteURL string) *ImageService {
	return &ImageService{
		settingService: settingService,
		userService:    userService,
		siteURL:        siteURL,
	}
}

// Upload handles the complete image upload pipeline.
func (s *ImageService) Upload(ctx context.Context, userID uint, file multipart.File, header *multipart.FileHeader, progress onedrive.ProgressFunc) (*model.Image, *model.LinkFormats, error) {
	// Validate OneDrive is configured
	if !s.settingService.HasOneDriveConfig() {
		return nil, nil, ErrOneDriveNotConfigured
	}

	// Validate the actual file type instead of trusting request headers.
	mimeType, err := detectContentMimeType(file)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to inspect file type: %w", err)
	}
	if !s.isAllowedType(mimeType) {
		return nil, nil, ErrFileTypeNotAllowed
	}

	// Validate file size against configured max
	maxSizeStr, _ := s.settingService.Get(SettingMaxFileSize)
	var maxSize int64 = 20 * 1024 * 1024 // default 20MB
	if maxSizeStr != "" {
		fmt.Sscanf(maxSizeStr, "%d", &maxSize)
	}
	if header.Size > maxSize {
		return nil, nil, fmt.Errorf("file size %d exceeds maximum allowed size of %d bytes", header.Size, maxSize)
	}

	// Check user storage quota
	user, err := s.userService.GetUserByID(userID)
	if err != nil {
		return nil, nil, err
	}
	if !user.CanUpload(header.Size) {
		return nil, nil, ErrStorageExceeded
	}

	// Get OneDrive client
	client, err := s.getOneDriveClient()
	if err != nil {
		return nil, nil, err
	}

	// Build upload path: {base_path}/{YYYY}/{MM}/{DD}/{uuid}.{ext}
	basePath, _ := s.settingService.Get(SettingBasePath)
	if basePath == "" {
		basePath = "/Images"
	}
	ext := extensionFromMimeType(mimeType)
	uniqueName := uuid.New().String() + ext
	now := time.Now()
	uploadPath := fmt.Sprintf("%s/%d/%02d/%02d/%s",
		strings.TrimRight(basePath, "/"),
		now.Year(), now.Month(), now.Day(),
		uniqueName)

	// Ensure the folder structure exists
	folderPath := fmt.Sprintf("%s/%d/%02d/%02d",
		strings.TrimRight(basePath, "/"),
		now.Year(), now.Month(), now.Day())
	if err := client.EnsureFolderPath(ctx, folderPath); err != nil {
		return nil, nil, fmt.Errorf("failed to create folder structure: %w", err)
	}

	// Upload to OneDrive
	var item *onedrive.DriveItem

	if header.Size <= 4*1024*1024 {
		// Small file: direct upload
		item, err = client.UploadSmall(ctx, uploadPath, file, header.Size, mimeType)
	} else {
		// Large file: chunked upload
		// Need a ReadSeeker for chunked upload
		seeker, ok := file.(io.ReadSeeker)
		if !ok {
			// Read entire file into memory (fallback for non-seekable)
			data, readErr := io.ReadAll(file)
			if readErr != nil {
				return nil, nil, fmt.Errorf("failed to read file: %w", readErr)
			}
			seeker = &byteReadSeeker{data: data, pos: 0}
			item, err = client.UploadLarge(ctx, uploadPath, seeker, header.Size, mimeType, 5, progress)
		} else {
			item, err = client.UploadLarge(ctx, uploadPath, seeker, header.Size, mimeType, 5, progress)
		}
	}

	if err != nil {
		return nil, nil, fmt.Errorf("upload to OneDrive failed: %w", err)
	}

	// Get thumbnail URL
	thumbnailURL := onedrive.GetThumbnailURL(item)
	if thumbnailURL == "" {
		// Try getting from the file directly
		if fullItem, err := client.GetFile(ctx, uploadPath); err == nil {
			thumbnailURL = onedrive.GetThumbnailURL(fullItem)
		}
	}

	// Get direct download URL
	directURL := item.DownloadURL
	if directURL == "" {
		if fullItem, err := client.GetFile(ctx, uploadPath); err == nil {
			directURL = fullItem.DownloadURL
		}
	}

	// Create share link as fallback for direct URL
	if directURL == "" {
		shareURL, err := client.CreateShareLink(ctx, item.Id)
		if err == nil {
			directURL = shareURL
		}
	}

	// Save image record
	img := &model.Image{
		UserID:         userID,
		Filename:       uniqueName,
		OriginalName:   header.Filename,
		Size:           header.Size,
		MimeType:       mimeType,
		OneDriveItemID: item.Id,
		OneDrivePath:   uploadPath,
		ThumbnailURL:   thumbnailURL,
		DirectURL:      directURL,
	}

	if err := db.GetDB().Create(img).Error; err != nil {
		// Try to clean up OneDrive file on DB error
		client.DeleteFile(ctx, item.Id)
		return nil, nil, fmt.Errorf("failed to save image record: %w", err)
	}

	// Update user storage usage
	if err := s.userService.UpdateStorageUsed(userID, header.Size); err != nil {
		// Non-fatal: image is uploaded, just log the error
	}

	// Generate link formats
	links := s.GenerateLinkFormats(img)

	return img, links, nil
}

// GetUserImages returns paginated images for a user.
func (s *ImageService) GetUserImages(userID uint, page, perPage int) ([]model.Image, int64, error) {
	var images []model.Image
	var total int64

	query := db.GetDB().Model(&model.Image{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	if err := query.Order("created_at DESC").Offset(offset).Limit(perPage).Find(&images).Error; err != nil {
		return nil, 0, err
	}

	return images, total, nil
}

// GetAllImages returns paginated images (admin view).
func (s *ImageService) GetAllImages(search *model.ImageSearchReq) ([]model.Image, int64, error) {
	var images []model.Image
	var total int64

	query := db.GetDB().Model(&model.Image{})

	if search.Keyword != "" {
		query = query.Where("original_name LIKE ? OR filename LIKE ?",
			"%"+search.Keyword+"%", "%"+search.Keyword+"%")
	}
	if search.UserID > 0 {
		query = query.Where("user_id = ?", search.UserID)
	}
	if search.MimeType != "" {
		query = query.Where("mime_type LIKE ?", search.MimeType+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortBy := safeImageSortColumn(search.SortBy)
	order := "DESC"
	if search.Order == "asc" {
		order = "ASC"
	}

	if err := query.Order(sortBy + " " + order).
		Offset(search.Offset()).Limit(search.PerPage).
		Find(&images).Error; err != nil {
		return nil, 0, err
	}

	return images, total, nil
}

// GetImageByID returns a single image by ID.
func (s *ImageService) GetImageByID(id uint, userID uint) (*model.Image, error) {
	var img model.Image
	if err := db.GetDB().First(&img, id).Error; err != nil {
		return nil, ErrImageNotFound
	}

	// Only owner or admin can view
	if img.UserID != userID {
		user, err := s.userService.GetUserByID(userID)
		if err != nil || !user.IsAdmin() {
			return nil, ErrNotOwner
		}
	}

	return &img, nil
}

// DeleteImage deletes an image from OneDrive and the database.
func (s *ImageService) DeleteImage(id uint, userID uint) error {
	var img model.Image
	if err := db.GetDB().First(&img, id).Error; err != nil {
		return ErrImageNotFound
	}

	// Check ownership (admin can delete any)
	if img.UserID != userID {
		user, err := s.userService.GetUserByID(userID)
		if err != nil || !user.IsAdmin() {
			return ErrNotOwner
		}
	}

	// Delete from OneDrive
	client, err := s.getOneDriveClient()
	if err == nil {
		_ = client.DeleteFile(context.Background(), img.OneDriveItemID)
	}

	// Delete from database
	if err := db.GetDB().Delete(&img).Error; err != nil {
		return err
	}

	// Update user storage usage
	_ = s.userService.UpdateStorageUsed(img.UserID, -img.Size)

	return nil
}

// GetFreshDownloadURL retrieves a current OneDrive download URL for an image.
func (s *ImageService) GetFreshDownloadURL(ctx context.Context, img *model.Image) (string, error) {
	if img == nil {
		return "", ErrImageNotFound
	}

	client, err := s.getOneDriveClient()
	if err != nil {
		return "", err
	}

	if img.OneDriveItemID != "" {
		if directURL, err := client.GetDownloadURL(ctx, img.OneDriveItemID); err == nil && directURL != "" {
			return directURL, nil
		}
	}

	if img.OneDrivePath != "" {
		item, err := client.GetFile(ctx, img.OneDrivePath)
		if err != nil {
			return "", err
		}
		if item.DownloadURL != "" {
			return item.DownloadURL, nil
		}
	}

	return "", fmt.Errorf("no download URL available")
}

// BatchDeleteImages deletes multiple images.
func (s *ImageService) BatchDeleteImages(ids []uint, userID uint) error {
	for _, id := range ids {
		if err := s.DeleteImage(id, userID); err != nil {
			return err
		}
	}
	return nil
}

// GenerateLinkFormats generates all link formats for an image.
func (s *ImageService) GenerateLinkFormats(img *model.Image) *model.LinkFormats {
	publicURL := s.PublicImageURL(img)

	return &model.LinkFormats{
		URL:      publicURL,
		Markdown: fmt.Sprintf("![%s](%s)", img.OriginalName, publicURL),
		BBCode:   fmt.Sprintf("[img]%s[/img]", publicURL),
		HTML:     fmt.Sprintf("<img src=\"%s\" alt=\"%s\" />", publicURL, img.OriginalName),
		Direct:   publicURL,
	}
}

// PublicImageURL returns the stable site URL for an image.
func (s *ImageService) PublicImageURL(img *model.Image) string {
	// Prefer site_url from DB settings (set via admin panel), fall back to config
	siteURL := s.siteURL
	if s.settingService != nil {
		if dbURL, _ := s.settingService.Get(SettingSiteURL); dbURL != "" {
			siteURL = dbURL
		}
	}
	if siteURL != "" {
		siteURL = strings.TrimRight(siteURL, "/")
	}
	if siteURL == "" {
		siteURL = ""
	}
	return fmt.Sprintf("%s/api/public/image/%d/%s", siteURL, img.ID, img.Filename)
}

func (s *ImageService) oneDriveClientConfig() onedrive.ClientConfig {
	var clientID, clientSecret, redirectURI, refreshToken, region, apiURL, apiToken string
	if s.settingService != nil {
		clientID, _ = s.settingService.Get(SettingClientID)
		clientSecret, _ = s.settingService.Get(SettingClientSecret)
		redirectURI, _ = s.settingService.Get(SettingRedirectURI)
		refreshToken, _ = s.settingService.Get(SettingRefreshToken)
		region, _ = s.settingService.Get(SettingRegion)
		apiURL, _ = s.settingService.Get(SettingApiURL)
		apiToken, _ = s.settingService.Get(SettingApiToken)
	}

	if region == "" {
		region = "global"
	}

	return onedrive.ClientConfig{
		ClientID:       clientID,
		ClientSecret:   clientSecret,
		RedirectURI:    redirectURI,
		RefreshToken:   refreshToken,
		ApiURL:         apiURL,
		ApiToken:       apiToken,
		Region:         region,
		OnTokenRefresh: s.persistOneDriveTokens,
	}
}

func (s *ImageService) oneDriveAccessToken() string {
	if s.settingService == nil {
		return ""
	}
	accessToken, _ := s.settingService.Get(SettingAccessToken)
	return accessToken
}

func (s *ImageService) getOneDriveClient() (*onedrive.Client, error) {
	client := onedrive.NewClient(s.oneDriveClientConfig())

	if accessToken := s.oneDriveAccessToken(); accessToken != "" {
		client.SetAccessToken(accessToken)
	}

	return client, nil
}

func (s *ImageService) persistOneDriveTokens(accessToken, refreshToken string) error {
	if s.settingService == nil {
		return nil
	}
	if accessToken != "" {
		if err := s.settingService.Set(SettingAccessToken, accessToken); err != nil {
			return err
		}
	}
	if refreshToken != "" {
		if err := s.settingService.Set(SettingRefreshToken, refreshToken); err != nil {
			return err
		}
	}
	return nil
}

// isAllowedType checks if the MIME type is allowed.
func (s *ImageService) isAllowedType(mimeType string) bool {
	allowedTypes := []string{
		"image/png", "image/jpeg", "image/gif", "image/webp",
		"image/bmp", "image/tiff", "image/x-icon",
	}
	for _, allowed := range allowedTypes {
		if mimeType == allowed {
			return true
		}
	}
	return false
}

func detectContentMimeType(file multipart.File) (string, error) {
	mime, err := mimetype.DetectReader(file)
	if err != nil {
		return "", err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	if mime == nil || mime.String() == "application/octet-stream" {
		return "", ErrFileTypeNotAllowed
	}
	return mime.String(), nil
}

// extensionFromMimeType returns file extension based on MIME type.
func extensionFromMimeType(mimeType string) string {
	switch mimeType {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "image/bmp":
		return ".bmp"
	case "image/svg+xml":
		return ".svg"
	case "image/x-icon":
		return ".ico"
	case "image/tiff":
		return ".tiff"
	default:
		return ".png"
	}
}

func safeImageSortColumn(sortBy string) string {
	switch sortBy {
	case "created_at", "size", "filename", "original_name", "mime_type":
		return sortBy
	default:
		return "created_at"
	}
}

// byteReadSeeker implements io.ReadSeeker for in-memory byte slices.
type byteReadSeeker struct {
	data []byte
	pos  int64
}

func (b *byteReadSeeker) Read(p []byte) (int, error) {
	if b.pos >= int64(len(b.data)) {
		return 0, io.EOF
	}
	n := copy(p, b.data[b.pos:])
	b.pos += int64(n)
	return n, nil
}

func (b *byteReadSeeker) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekStart:
		b.pos = offset
	case io.SeekCurrent:
		b.pos += offset
	case io.SeekEnd:
		b.pos = int64(len(b.data)) + offset
	}
	if b.pos < 0 {
		return 0, errors.New("seek before start")
	}
	return b.pos, nil
}
