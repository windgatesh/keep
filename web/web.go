package web

import (
	"embed"
	"io/fs"
)

const (
	folder   = "dist"
	homePage = "index.html"
)

//go:embed all:dist
var built embed.FS

func Files() fs.FS {
	files, err := fs.Sub(built, folder)

	if err != nil {
		return nil
	}

	if _, err := fs.Stat(files, homePage); err != nil {
		return nil
	}

	return files
}
