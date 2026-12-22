// Package static holds the web UI, embedded into the binary.
package static

import "embed"

//go:embed index.html run-volume-v-orange-32.png
var FS embed.FS
