package model

import "time"

// Image represents an uploaded image stored on OneDrive.
type Image struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	UserID         uint      `json:"user_id" gorm:"index;not null"`
	Filename       string    `json:"filename" gorm:"size:255;not null"`
	OriginalName   string    `json:"original_name" gorm:"size:255;not null"`
	Size           int64     `json:"size" gorm:"not null"`
	MimeType       string    `json:"mime_type" gorm:"size:64;not null"`
	Width          int       `json:"width" gorm:"not null;default:0"`
	Height         int       `json:"height" gorm:"not null;default:0"`
	OneDriveItemID string    `json:"onedrive_item_id" gorm:"size:128;uniqueIndex"`
	OneDrivePath   string    `json:"onedrive_path" gorm:"size:512;not null"`
	ThumbnailURL   string    `json:"thumbnail_url" gorm:"size:512"`
	DirectURL      string    `json:"direct_url" gorm:"size:512"`
	CreatedAt      time.Time `json:"created_at"`
}

// LinkFormats holds various embed link formats for an image.
type LinkFormats struct {
	URL      string `json:"url"`
	Markdown string `json:"markdown"`
	BBCode   string `json:"bbcode"`
	HTML     string `json:"html"`
	Direct   string `json:"direct"`
}
