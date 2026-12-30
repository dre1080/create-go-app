// Package templates embeds the generated Go project template tree.
package templates

import "embed"

// ProjectFS holds the embedded template tree under project/.
//
//go:embed all:project
var ProjectFS embed.FS
