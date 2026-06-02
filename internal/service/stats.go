package service

import (
	"context"
	"time"

	"github.com/onedrive-image-hosting/internal/db"
	"github.com/onedrive-image-hosting/internal/model"
)

// StatsService handles dashboard statistics.
type StatsService struct {
	settingService *SettingService
}

// NewStatsService creates a new StatsService.
func NewStatsService(settingService *SettingService) *StatsService {
	return &StatsService{
		settingService: settingService,
	}
}

// GetDashboardStats returns all dashboard statistics.
func (s *StatsService) GetDashboardStats() (*model.DashboardStats, error) {
	stats := &model.DashboardStats{}

	// Total images
	db.GetDB().Model(&model.Image{}).Count(&stats.TotalImages)

	// Total users
	db.GetDB().Model(&model.User{}).Count(&stats.TotalUsers)

	// Total storage used
	db.GetDB().Model(&model.User{}).Select("COALESCE(SUM(storage_used), 0)").Scan(&stats.TotalStorageUsed)

	// OneDrive quota
	if s.settingService.HasOneDriveConfig() {
		imgSvc := NewImageService(s.settingService, NewUserService(), "")
		client, err := imgSvc.getOneDriveClient()
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			drive, err := client.GetDriveQuota(ctx)
			if err == nil {
				stats.OneDriveTotal = drive.Quota.Total
				stats.OneDriveUsed = drive.Quota.Used
			}
		}
	}

	// Recent uploads (last 30 days, grouped by day)
	var recentUploads []model.DayCount
	db.GetDB().Model(&model.Image{}).
		Select("DATE(created_at) as date, COUNT(*) as count").
		Where("created_at >= ?", time.Now().AddDate(0, 0, -30)).
		Group("DATE(created_at)").
		Order("date ASC").
		Scan(&recentUploads)

	stats.RecentUploads = recentUploads

	return stats, nil
}
