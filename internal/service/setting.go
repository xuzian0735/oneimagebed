package service

import (
	"time"

	"github.com/onedrive-image-hosting/internal/db"
	"github.com/onedrive-image-hosting/internal/model"
	"gorm.io/gorm/clause"
)

// Setting keys for OneDrive configuration.
const (
	SettingClientID     = "onedrive_client_id"
	SettingClientSecret = "onedrive_client_secret"
	SettingRefreshToken = "onedrive_refresh_token"
	SettingAccessToken  = "onedrive_access_token"
	SettingRedirectURI  = "onedrive_redirect_uri"
	SettingRegion       = "onedrive_region"
	SettingBasePath     = "onedrive_base_path"
	SettingApiURL       = "onedrive_api_url"
	SettingApiToken     = "onedrive_api_token"
	SettingSiteName     = "site_name"
	SettingSiteDesc     = "site_description"
	SettingLogoURL      = "site_logo_url"
	SettingGuestUpload  = "guest_upload"
	SettingMaxFileSize  = "max_file_size"
	SettingSiteURL      = "site_url"
	SettingAdminToken   = "admin_token"
)

// SettingService handles system settings.
type SettingService struct{}

// NewSettingService creates a new SettingService.
func NewSettingService() *SettingService {
	return &SettingService{}
}

// Get returns a setting value by key.
func (s *SettingService) Get(key string) (string, error) {
	var setting model.Setting
	if err := db.GetDB().Where("key = ?", key).First(&setting).Error; err != nil {
		return "", err
	}
	return setting.Value, nil
}

// GetAll returns all settings as a map.
func (s *SettingService) GetAll() (map[string]string, error) {
	var settings []model.Setting
	if err := db.GetDB().Find(&settings).Error; err != nil {
		return nil, err
	}
	result := make(map[string]string)
	for _, setting := range settings {
		result[setting.Key] = setting.Value
	}
	return result, nil
}

// Set updates or creates a setting.
func (s *SettingService) Set(key, value string) error {
	setting := model.Setting{
		Key:       key,
		Value:     value,
		UpdatedAt: time.Now(),
	}
	// Use ON CONFLICT upsert — GORM's Save does UPDATE (non-zero PK) which
	// silently does nothing when the row doesn't exist yet.
	return db.GetDB().Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&setting).Error
}

// SetMultiple updates multiple settings at once.
func (s *SettingService) SetMultiple(settings map[string]string) error {
	for key, value := range settings {
		if err := s.Set(key, value); err != nil {
			return err
		}
	}
	return nil
}

// Delete removes a setting.
func (s *SettingService) Delete(key string) error {
	return db.GetDB().Where("key = ?", key).Delete(&model.Setting{}).Error
}

// GetPublicSettings returns settings safe for public exposure.
func (s *SettingService) GetPublicSettings() map[string]string {
	all, _ := s.GetAll()

	public := make(map[string]string)
	// Only expose safe keys
	safeKeys := []string{SettingSiteName, SettingSiteDesc, SettingLogoURL, SettingSiteURL, SettingGuestUpload, SettingMaxFileSize}
	for _, key := range safeKeys {
		if val, ok := all[key]; ok {
			public[key] = val
		}
	}
	return public
}

// GetOneDriveSettings returns OneDrive-related settings.
func (s *SettingService) GetOneDriveSettings() map[string]string {
	all, _ := s.GetAll()

	onedrive := make(map[string]string)
	odKeys := []string{SettingClientID, SettingRefreshToken, SettingRedirectURI, SettingRegion, SettingBasePath, SettingApiURL}
	for _, key := range odKeys {
		if val, ok := all[key]; ok {
			onedrive[key] = val
		}
	}
	return onedrive
}

// HasOneDriveConfig returns true if OneDrive is configured (either direct or via proxy API).
func (s *SettingService) HasOneDriveConfig() bool {
	clientID, _ := s.Get(SettingClientID)
	apiURL, _ := s.Get(SettingApiURL)
	refreshToken, _ := s.Get(SettingRefreshToken)
	// Proxy mode: api_url + refresh_token is sufficient
	if apiURL != "" && refreshToken != "" {
		return true
	}
	// Direct mode: client_id + refresh_token required
	return clientID != "" && refreshToken != ""
}
