package daemon

import "embed"

//go:embed dist/*
var distFS embed.FS
