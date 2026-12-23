package ssg

import "strings"

type FrontMatter struct {
	Title       string
	Description string
	Date        string
	Layout      string
	Params      map[string]string
}

func parseFrontMatter(src string) (FrontMatter, string) {
	fm := FrontMatter{Params: map[string]string{}}
	src = strings.ReplaceAll(src, "\r\n", "\n")
	if !strings.HasPrefix(src, "---\n") {
		return fm, src
	}
	rest := src[len("---\n"):]
	idx := strings.Index(rest, "\n---")
	if idx == -1 {
		return fm, src
	}
	header := rest[:idx]
	body := rest[idx+len("\n---"):]
	body = strings.TrimPrefix(body, "\n")

	for _, line := range strings.Split(header, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = unquote(strings.TrimSpace(val))
		switch key {
		case "title":
			fm.Title = val
		case "description":
			fm.Description = val
		case "date":
			fm.Date = val
		case "layout":
			fm.Layout = val
		default:
			fm.Params[key] = val
		}
	}
	return fm, body
}

func unquote(src string) string {
	if len(src) >= 2 {
		if (src[0] == '"' && src[len(src)-1] == '"') || (src[0] == '\'' && src[len(src)-1] == '\'') {
			return src[1 : len(src)-1]
		}
	}
	return src
}
