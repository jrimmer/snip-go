package snip

import "embed"

//go:embed filters/*.yaml
var embeddedFilters embed.FS
