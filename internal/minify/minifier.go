package minify

import (
	"path/filepath"
	"strings"
)

type Minifier struct{}

func New() *Minifier {
	return &Minifier{}
}

// Type of media based on file extension alone.
func MediaExtType(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".html":
		return "text/html"
	case ".css":
		return "text/css"
	case ".js":
		return "application/javascript"
	case ".json":
		return "application/json"
	default:
		return ""
	}
}

func Supported(path string) bool {
	return MediaExtType(path) != ""
}

func (mini *Minifier) MinifyBytes(mediaType string, data []byte) []byte {
	switch mediaType {
	case "text/html":
		return []byte(minifyHTML(string(data)))
	case "text/css":
		return []byte(minifyCSS(string(data)))
	case "application/javascript":
		return []byte(minifyJS(string(data)))
	case "application/json":
		return minifyJSON(data)
	default:
		return data // TODO: handle unsupported error
	}
}
