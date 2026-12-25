package ssg

import "strings"

type FrontMatter struct {
	Title       string
	Description string
	Date        string
	Layout      string
	Params      map[string]any
}

func parseFrontMatter(src string) (FrontMatter, string) {
	fm := FrontMatter{Params: map[string]any{}}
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

	lines := strings.Split(header, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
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
			if val == "" {
				// block sequence of values
				var items []string
				for i+1 < len(lines) {
					next := strings.TrimSpace(lines[i+1])
					if !strings.HasPrefix(next, "- ") && next != "-" {
						break
					}
					items = append(items, unquote(strings.TrimSpace(strings.TrimPrefix(next, "-"))))
					i++
				}
				if len(items) > 0 {
					fm.Params[key] = items
				}
			} else if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
				// flow sequence of values
				fm.Params[key] = splitFlowList(val[1 : len(val)-1])
			} else {
				// single value
				fm.Params[key] = val
			}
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

func splitFlowList(s string) []string {
	var items []string
	var cur strings.Builder
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			cur.WriteByte(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
			cur.WriteByte(c)
		case ',':
			items = append(items, unquote(strings.TrimSpace(cur.String())))
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	if item := strings.TrimSpace(cur.String()); item != "" {
		items = append(items, unquote(item))
	}
	return items
}
