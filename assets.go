// Package assets is the single-file distribution boundary.
package assets
import "embed"

//go:embed web/dist
var Web embed.FS

//go:embed config/deck.json
var Default []byte
