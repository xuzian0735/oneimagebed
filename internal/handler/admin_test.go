package handler

import (
	"testing"

	"github.com/onedrive-image-hosting/internal/service"
)

func TestSensitiveSettingsAreMasked(t *testing.T) {
	for _, key := range []string{
		service.SettingClientSecret,
		service.SettingRefreshToken,
		service.SettingAccessToken,
		service.SettingApiToken,
		service.SettingAdminToken,
	} {
		if !isSensitiveSetting(key) {
			t.Fatalf("%s should be treated as sensitive", key)
		}
	}

	if isSensitiveSetting(service.SettingSiteName) {
		t.Fatal("site name should not be treated as sensitive")
	}
}
