// Package static holds the web UI, embedded into the binary.
package static

import "embed"

//go:embed index.html
var FS embed.FS
