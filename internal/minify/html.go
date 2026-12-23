package minify

import "strings"

type htmlNode struct {
	kind    int // 0 = text, 1 = tag, 2 = raw
	text    string
	name    string
	closing bool
}

func minifyHTML(src string) string {
	nodes := tokenizeHTML(src)
	var out strings.Builder
	for idx, node := range nodes {
		switch node.kind {
		case 1, 2:
			out.WriteString(node.text)
		case 0:
			if isAllWhitespace(node.text) {
				if keepSpaceBetween(nodes, idx) {
					out.WriteByte(' ')
				}
				continue
			}
			out.WriteString(collapseHTMLSpace(node.text))
		}
	}
	return out.String()
}

func tokenizeHTML(src string) []htmlNode {
	var nodes []htmlNode
	i, n := 0, len(src)
	for i < n {
		if strings.HasPrefix(src[i:], "<!--") {
			end := strings.Index(src[i+4:], "-->")
			if end == -1 {
				break
			}
			i += 4 + end + 3
			continue
		}
		if src[i] == '<' {
			j := i + 1
			var quote byte
			for j < n {
				c := src[j]
				if quote != 0 {
					if c == quote {
						quote = 0
					}
				} else if c == '"' || c == '\'' {
					quote = c
				} else if c == '>' {
					break
				}
				j++
			}
			if j >= n {
				nodes = append(nodes, htmlNode{kind: 0, text: src[i:]})
				break
			}
			tag := src[i : j+1]
			name := tagName(tag)
			closing := strings.HasPrefix(tag, "</")
			selfClose := strings.HasSuffix(strings.TrimSpace(tag), "/>")
			nodes = append(nodes, htmlNode{kind: 1, text: minifyTag(tag), name: name, closing: closing})
			i = j + 1
			if isPreserveTag(name) && !closing && !selfClose {
				closeTag := "</" + name
				idx := indexFold(src[i:], closeTag)
				if idx == -1 {
					nodes = append(nodes, htmlNode{kind: 2, text: src[i:]})
					i = n
				} else {
					nodes = append(nodes, htmlNode{kind: 2, text: src[i : i+idx]})
					i += idx
				}
			}
			continue
		}
		j := i
		for j < n && src[j] != '<' {
			j++
		}
		nodes = append(nodes, htmlNode{kind: 0, text: src[i:j]})
		i = j
	}
	return nodes
}

func keepSpaceBetween(nodes []htmlNode, idx int) bool {
	if idx > 0 {
		prev := nodes[idx-1]
		if prev.kind == 1 && prev.closing && isInlineTag(prev.name) {
			return true
		}
	}
	if idx+1 < len(nodes) {
		next := nodes[idx+1]
		if next.kind == 1 && !next.closing && isInlineTag(next.name) {
			return true
		}
	}
	return false
}

func isAllWhitespace(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isWhitespace(s[i]) {
			return false
		}
	}
	return true
}

func isInlineTag(name string) bool {
	switch name {
	case "a", "abbr", "b", "bdi", "bdo", "br", "button", "cite", "code", "data",
		"del", "dfn", "em", "i", "img", "input", "ins", "kbd", "label", "mark",
		"meter", "output", "picture", "progress", "q", "s", "samp", "select",
		"small", "span", "strong", "sub", "sup", "textarea", "time", "u", "var",
		"video", "audio", "wbr":
		return true
	default:
		return false
	}
}

func minifyTag(tag string) string {
	var out strings.Builder
	var quote byte
	prevSpace := false
	for i := 0; i < len(tag); i++ {
		c := tag[i]
		if quote != 0 {
			out.WriteByte(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			out.WriteByte(c)
			prevSpace = false
			continue
		}
		if isWhitespace(c) {
			if !prevSpace {
				out.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		out.WriteByte(c)
		prevSpace = false
	}
	s := out.String()
	if strings.HasSuffix(s, " >") {
		s = s[:len(s)-2] + ">"
	}
	return s
}

func collapseHTMLSpace(s string) string {
	var out strings.Builder
	prevSpace := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isWhitespace(c) {
			if !prevSpace {
				out.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		out.WriteByte(c)
		prevSpace = false
	}
	return out.String()
}

func tagName(tag string) string {
	s := strings.TrimPrefix(tag, "<")
	s = strings.TrimPrefix(s, "/")
	s = strings.TrimLeft(s, " \t\r\n\f")
	end := 0
	for end < len(s) {
		c := s[end]
		if isWhitespace(c) || c == '>' || c == '/' {
			break
		}
		end++
	}
	return strings.ToLower(s[:end])
}

func isPreserveTag(name string) bool {
	switch name {
	case "pre", "textarea", "script", "style":
		return true
	default:
		return false
	}
}

func indexFold(s string, sub string) int {
	return strings.Index(strings.ToLower(s), strings.ToLower(sub))
}

func isWhitespace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f'
}
