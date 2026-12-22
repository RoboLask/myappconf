// Package assets contains the embedded desktop configuration snapshot
// (Cinnamon panel/theme/spices/keybindings, Albert, Plank, autostart entries).
package assets

import "embed"

// FS holds everything under the assets directory at build time.
//
//go:embed cinnamon albert plank autostart
var FS embed.FS
