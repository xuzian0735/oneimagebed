package router

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/onedrive-image-hosting/internal/handler"
	"github.com/onedrive-image-hosting/internal/middleware"
)

// SetupRouter configures all routes and returns the Gin engine.
func SetupRouter(
	authHandler *handler.AuthHandler,
	uploadHandler *handler.UploadHandler,
	imageHandler *handler.ImageHandler,
	adminHandler *handler.AdminHandler,
	publicHandler *handler.PublicHandler,
	authMiddleware *middleware.AuthMiddleware,
	staticFS fs.FS,
) *gin.Engine {
	r := gin.Default()

	// CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// Apply auth middleware globally
	r.Use(authMiddleware.Auth())

	// API routes
	api := r.Group("/api")

	// Public routes (no additional auth required)
	{
		api.GET("/public/site-config", publicHandler.SiteConfig)
		api.GET("/public/image/:id/:filename", publicHandler.ServeImage)
	}

	// Auth routes
	auth := api.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.GET("/me", authMiddleware.AuthRequired(), authHandler.GetMe)
	}

	// User routes (login required)
	user := api.Group("", authMiddleware.AuthRequired())
	{
		user.POST("/upload", uploadHandler.Upload)
		user.GET("/images", imageHandler.ListImages)
		user.GET("/images/:id", imageHandler.GetImage)
		user.DELETE("/images/:id", imageHandler.DeleteImage)
		user.POST("/images/batch-delete", imageHandler.BatchDeleteImages)
	}

	// Guest upload (only if guest upload is enabled)
	guestUpload := api.Group("")
	{
		guestUpload.POST("/upload/guest", uploadHandler.GuestUpload)
	}

	// Admin routes (admin role required)
	admin := api.Group("/admin", authMiddleware.AuthAdmin())
	{
		admin.GET("/stats", adminHandler.GetStats)
		admin.GET("/images", adminHandler.ListAllImages)
		admin.DELETE("/images/:id", adminHandler.DeleteAnyImage)

		admin.GET("/users", adminHandler.ListUsers)
		admin.POST("/users", adminHandler.CreateUser)
		admin.PUT("/users/:id", adminHandler.UpdateUser)
		admin.DELETE("/users/:id", adminHandler.DeleteUser)

		admin.GET("/settings", adminHandler.GetSettings)
		admin.PUT("/settings", adminHandler.UpdateSettings)

		admin.GET("/onedrive/auth-url", adminHandler.GetOAuthURL)
		admin.POST("/onedrive/callback", adminHandler.OAuthCallback)
		admin.GET("/onedrive/status", adminHandler.OAuthStatus)
	}

	// Serve frontend static files and SPA catch-all
	if staticFS != nil {
		serveFrontend(r, staticFS)
	}

	// Health check (registered after frontend catch-all since it's under /api which is skipped)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}

// serveFrontend serves the embedded frontend SPA.
func serveFrontend(r *gin.Engine, embeddedFS fs.FS) {
	// Serve static assets
	distFS, err := fs.Sub(embeddedFS, "dist")
	if err != nil {
		// Try without subdirectory
		distFS = embeddedFS
	}

	fileServer := http.FileServer(http.FS(distFS))

	r.Use(func(c *gin.Context) {
		path := c.Request.URL.Path

		// Skip API routes
		if strings.HasPrefix(path, "/api") {
			c.Next()
			return
		}

		// Try serving the file directly
		filePath := strings.TrimPrefix(path, "/")
		if filePath == "" {
			filePath = "index.html"
		}

		// Check if file exists in embedded FS
		f, err := distFS.Open(filePath)
		if err == nil {
			f.Close()
			fileServer.ServeHTTP(c.Writer, c.Request)
			c.Abort()
			return
		}

		// SPA fallback: serve index.html for all non-file routes
		indexFile, err := distFS.Open("index.html")
		if err == nil {
			indexFile.Close()
			c.Request.URL.Path = "/index.html"
			fileServer.ServeHTTP(c.Writer, c.Request)
			c.Abort()
			return
		}

		c.Next()
	})
}

// context key for storing services (simplified DI)
type contextKey string

const (
	KeyUserService    contextKey = "userService"
	KeyImageService   contextKey = "imageService"
	KeySettingService contextKey = "settingService"
	KeyAuthService    contextKey = "authService"
)

// SetServices stores services in the Gin engine for handler access.
func SetServices(r *gin.Engine, services map[contextKey]interface{}) {
	for k, v := range services {
		r.Use(func(c *gin.Context) {
			c.Set(string(k), v)
			c.Next()
		})
	}
}

// GetService retrieves a service from the Gin context.
func GetService(c *gin.Context, key contextKey) interface{} {
	val, _ := c.Get(string(key))
	return val
}
