package public

import "embed"

// Public embeds the frontend build output.
// The dist folder will be populated when the frontend is built.
//
//go:embed all:dist
var Public embed.FS
