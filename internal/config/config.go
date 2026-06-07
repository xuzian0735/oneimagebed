package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds all configuration for the application.
type Config struct {
	ServerPort     int         `json:"server_port"`
	JwtSecret      string      `json:"jwt_secret"`
	TokenExpiresIn int         `json:"token_expires_in"` // hours
	Database       DatabaseCfg `json:"database"`
	Cors           CorsCfg     `json:"cors"`
	Upload         UploadCfg   `json:"upload"`
	SiteURL        string      `json:"site_url"`
	AdminToken     string      `json:"admin_token"`
	DataDir        string      `json:"data_dir"`
}

type DatabaseCfg struct {
	Type string `json:"type"` // sqlite3, mysql, postgres
	File string `json:"file"` // for sqlite3
	Host string `json:"host"`
	Port int    `json:"port"`
	User string `json:"user"`
	Pass string `json:"pass"`
	Name string `json:"name"`
}

type CorsCfg struct {
	AllowOrigins     []string `json:"allow_origins"`
	AllowMethods     []string `json:"allow_methods"`
	AllowHeaders     []string `json:"allow_headers"`
	AllowCredentials bool     `json:"allow_credentials"`
}

type UploadCfg struct {
	MaxFileSize     int64    `json:"max_file_size"`     // bytes, 0 = unlimited
	AllowedTypes    []string `json:"allowed_types"`     // MIME types, empty = all images
	GuestUpload     bool     `json:"guest_upload"`      // allow upload without login
	ChunkSize       int64    `json:"chunk_size"`        // MB for large uploads
	DefaultBasePath string   `json:"default_base_path"` // OneDrive root for images
}

func DefaultConfig() *Config {
	return &Config{
		ServerPort:     8080,
		JwtSecret:      randomString(32),
		TokenExpiresIn: 72,
		Database: DatabaseCfg{
			Type: "sqlite3",
			File: "data.db",
		},
		Cors: CorsCfg{
			AllowOrigins:     []string{"*"},
			AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Authorization", "Content-Type"},
			AllowCredentials: false,
		},
		Upload: UploadCfg{
			MaxFileSize:     20 * 1024 * 1024, // 20MB
			AllowedTypes:    []string{"image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp"},
			GuestUpload:     false,
			ChunkSize:       5, // 5MB chunks
			DefaultBasePath: "/Images",
		},
		SiteURL:    "http://localhost:8080",
		AdminToken: randomString(32),
	}
}

// Load reads config from JSON file, creating it with defaults if it doesn't exist.
// Environment variables with prefix IMG_ override JSON values.
func Load(configPath string) (*Config, error) {
	cfg := DefaultConfig()

	// Try to read config file
	data, err := os.ReadFile(configPath)
	if err == nil {
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("failed to parse config: %w", err)
		}
	}

	// Ensure data directory exists
	dataDir := filepath.Dir(configPath)
	if cfg.DataDir != "" {
		dataDir = cfg.DataDir
	}
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data dir: %w", err)
	}

	// Apply environment variable overrides (simple, without external dependency)
	applyEnvOverrides(cfg)

	// Auto-generate JWT secret if empty
	if cfg.JwtSecret == "" || cfg.JwtSecret == "auto_generated" {
		cfg.JwtSecret = randomString(32)
	}

	// Save config if it was newly created or modified
	if err == nil {
		// Config file exists; update it if env overrides changed anything
		saveCfg, _ := json.MarshalIndent(cfg, "", "  ")
		_ = os.WriteFile(configPath, saveCfg, 0644)
	} else {
		saveCfg, _ := json.MarshalIndent(cfg, "", "  ")
		if err := os.WriteFile(configPath, saveCfg, 0644); err != nil {
			return nil, fmt.Errorf("failed to write default config: %w", err)
		}
	}

	return cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("IMG_SERVER_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.ServerPort)
	}
	if v := os.Getenv("IMG_JWT_SECRET"); v != "" {
		cfg.JwtSecret = v
	}
	if v := os.Getenv("IMG_TOKEN_EXPIRES_IN"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.TokenExpiresIn)
	}
	if v := os.Getenv("IMG_DB_TYPE"); v != "" {
		cfg.Database.Type = v
	}
	if v := os.Getenv("IMG_DB_FILE"); v != "" {
		cfg.Database.File = v
	}
	if v := os.Getenv("IMG_DB_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v := os.Getenv("IMG_SITE_URL"); v != "" {
		cfg.SiteURL = v
	}
	if v := os.Getenv("IMG_ADMIN_TOKEN"); v != "" {
		cfg.AdminToken = v
	}
	if v := os.Getenv("IMG_UPLOAD_MAX_SIZE"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.Upload.MaxFileSize)
	}
	if v := os.Getenv("IMG_DATA_DIR"); v != "" {
		cfg.DataDir = v
	}
	if v := os.Getenv("IMG_CORS_ALLOW_ORIGINS"); v != "" {
		cfg.Cors.AllowOrigins = splitEnvList(v)
	}
	if v := os.Getenv("IMG_CORS_ALLOW_METHODS"); v != "" {
		cfg.Cors.AllowMethods = splitEnvList(v)
	}
	if v := os.Getenv("IMG_CORS_ALLOW_HEADERS"); v != "" {
		cfg.Cors.AllowHeaders = splitEnvList(v)
	}
	if v := os.Getenv("IMG_CORS_ALLOW_CREDENTIALS"); v != "" {
		if parsed, err := strconv.ParseBool(v); err == nil {
			cfg.Cors.AllowCredentials = parsed
		}
	}
}

func randomString(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func splitEnvList(v string) []string {
	parts := strings.Split(v, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}
