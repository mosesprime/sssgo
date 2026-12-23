package ssg

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/mosesprime/sssgo/internal/minify"
)

func minifyDir(dir string) error {
	mini := minify.New()
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !minify.Supported(path) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		mediaType := minify.MediaExtType(path)
		out := mini.MinifyBytes(mediaType, data)
		return os.WriteFile(path, out, 0o644)
	})
}
