package static

import (
	"io/fs"
	"log"
)

// FrontendFS holds the embedded frontend filesystem.
var FrontendFS fs.FS

// SetFrontendFS sets the frontend filesystem (called from main package with embed.FS).
func SetFrontendFS(f fs.FS) {
	FrontendFS = f
	log.Println("Frontend static files registered")
}

// GetFrontendFS returns the frontend filesystem for serving.
func GetFrontendFS() fs.FS {
	return FrontendFS
}
