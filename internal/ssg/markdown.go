package ssg

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

var (
	headingRe  = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	hrRe       = regexp.MustCompile(`^(?:\*\s*){3,}$|^(?:-\s*){3,}$|^(?:_\s*){3,}$`)
	ulRe       = regexp.MustCompile(`^[-*+]\s+`)
	olRe       = regexp.MustCompile(`^(\d+)\.\s+`)
	commentRe  = regexp.MustCompile(`(?s)<!--.*?-->`)
	codeSpanRe = regexp.MustCompile("`([^`]+)`")
	imageRe    = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)
	linkRe     = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	boldRe     = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	bold2Re    = regexp.MustCompile(`\b__([^_]+)__\b`)
	italicRe   = regexp.MustCompile(`\*([^*]+)\*`)
	italic2Re  = regexp.MustCompile(`\b_([^_]+)_\b`)
)

func renderMarkdown(src string) string {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var out strings.Builder
	i := 0
	for i < len(lines) {
		raw := lines[i]
		line := strings.TrimSpace(lines[i])
		if line == "" {
			i++
			continue
		}
		// HTML Comments
		if strings.HasPrefix(line, "<!--") {
			var comment []string
			for i < len(lines) {
				l := lines[i]
				comment = append(comment, l)
				i++
				if strings.Contains(l, "-->") {
					break
				}
			}
			out.WriteString(strings.Join(comment, "\n") + "\n")
			continue
		}
		// Code Block
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			fence := line[:3]
			lang := strings.TrimSpace(line[3:])
			i++
			var code []string
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), fence) {
				code = append(code, lines[i])
				i++
			}
			if i < len(lines) {
				i++
			}
			out.WriteString("<pre><code")
			if lang != "" {
				out.WriteString(` class="language-` + html.EscapeString(lang) + `"`)
			}
			out.WriteString(">")
			out.WriteString(html.EscapeString(strings.Join(code, "\n")))
			out.WriteString("</code></pre>\n")
			continue
		}
		// Heading
		if m := headingRe.FindStringSubmatch(line); m != nil {
			level := len(m[1])
			text := strings.TrimSpace(m[2])
			out.WriteString(fmt.Sprintf(`<h%d id="%s">%s</h%d>`+"\n", level, slugify(text), renderInline(text), level))
			i++
			continue
		}
		// Horizontal Rule
		if hrRe.MatchString(line) {
			out.WriteString("<hr>\n")
			i++
			continue
		}
		// Block Quotes
		if strings.HasPrefix(line, ">") {
			var bq []string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">") {
				l := strings.TrimSpace(lines[i])
				l = strings.TrimPrefix(l, ">")
				l = strings.TrimPrefix(l, " ")
				bq = append(bq, l)
				i++
			}
			out.WriteString("<blockquote>\n")
			out.WriteString(renderMarkdown(strings.Join(bq, "\n")))
			out.WriteString("</blockquote>")
			continue
		}
		// List
		if isListLine(line) {
			rendered, next := renderList(lines, i, leadingIndent(raw))
			out.WriteString(rendered)
			i = next
			continue
		}
		// Paragraph
		var par []string
		start := i
		for i < len(lines) {
			t := strings.TrimSpace(lines[i])
			if t == "" || headingRe.MatchString(t) || strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") || strings.HasPrefix(t, ">") || strings.HasPrefix(t, "<!--") || ulRe.MatchString(t) || olRe.MatchString(t) || hrRe.MatchString(t) {
				// if empty or another type of something
				break
			}
			par = append(par, t)
			i++
		}
		if len(par) == 0 {
			// prevent stall on unhandled block marker
			i = start + 1
			continue
		}
		out.WriteString("<p>" + renderInline(strings.Join(par, " ")) + "</p>\n")
	}
	return out.String()
}

func renderInline(src string) string {
	// protect comments while rendering
	var comments []string
	src = commentRe.ReplaceAllStringFunc(src, func(m string) string {
		comments = append(comments, m)
		return fmt.Sprintf("\x01%d\x01", len(comments)-1)
	})
	// protect code blocks while rendering
	var codes []string
	src = codeSpanRe.ReplaceAllStringFunc(src, func(m string) string {
		inner := m[1 : len(m)-1]
		codes = append(codes, "<code>"+html.EscapeString(inner)+"</code>")
		return fmt.Sprintf("\x00%d\x00", len(codes)-1)
	})
	src = html.EscapeString(src)
	src = imageRe.ReplaceAllString(src, `<img src="$2" alt="$1">`)
	src = linkRe.ReplaceAllString(src, `<a href="$2">$1</a>`)
	src = boldRe.ReplaceAllString(src, `<strong>$1</strong>`)
	src = bold2Re.ReplaceAllString(src, `<strong>$1</strong>`)
	src = italicRe.ReplaceAllString(src, `<em>$1</em>`)
	src = italic2Re.ReplaceAllString(src, `<em>$1</em>`)
	for i, c := range codes {
		src = strings.ReplaceAll(src, fmt.Sprintf("\x00%d\x00", i), c)
	}
	for i, c := range comments {
		src = strings.ReplaceAll(src, fmt.Sprintf("\x01%d\x01", i), c)
	}
	return src
}

func slugify(src string) string {
	src = strings.ToLower(src)
	var out strings.Builder
	lastDash := false
	for _, r := range src {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			out.WriteRune(r)
			lastDash = false
		case r == ' ' || r == '-' || r == '_':
			if !lastDash {
				out.WriteRune('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(out.String(), "-")
}

func isListLine(s string) bool {
	return olRe.MatchString(s) || ulRe.MatchString(s)
}

func leadingIndent(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ':
			n++
		case '\t':
			n += 4 // TODO: better way than 4 space hardcoded ident?
		default:
			return n
		}
	}
	return n
}

func renderList(lines []string, start int, baseIndent int) (string, int) {
	type listItem struct {
		content strings.Builder
	}

	first := strings.TrimSpace(lines[start])
	ordered := olRe.MatchString(first)

	var items []*listItem
	var current *listItem

	i := start
	for i < len(lines) {
		raw := lines[i]
		trimmed := strings.TrimSpace(raw)
		indent := leadingIndent(raw)
		if trimmed == "" {
			j := i + 1
			for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
				j++
			}
			if j >= len(lines) {
				break
			}
			nextIndent := leadingIndent(lines[j])
			nextTrim := strings.TrimSpace(lines[j])
			if nextIndent < baseIndent || (nextIndent == baseIndent && !isListLine(nextTrim)) {
				break
			}
			i = j
			continue
		}
		if indent < baseIndent {
			break
		}
		if indent > baseIndent {
			if current == nil {
				break
			}
			if isListLine(trimmed) {
				nested, next := renderList(lines, i, indent)
				current.content.WriteString("\n" + nested)
				i = next
				continue
			}
			if current.content.Len() > 0 {
				current.content.WriteString(" ")
			}
			current.content.WriteString(renderInline(trimmed))
			i++
			continue
		}
		if hrRe.MatchString(trimmed) {
			break
		}
		if !isListLine(trimmed) || ordered != olRe.MatchString(trimmed) {
			break
		}
		current = &listItem{}
		current.content.WriteString(renderInline(listItemText(trimmed)))
		items = append(items, current)
		i++
	}
	var out strings.Builder
	if ordered {
		startNum := 1
		if m := olRe.FindStringSubmatch(first); m != nil {
			startNum, _ = strconv.Atoi(m[1])
		}
		if startNum != 1 {
			out.WriteString(fmt.Sprintf(`<ol start="%d">`+"\n", startNum)) // TODO: ``+"" ???
		} else {
			out.WriteString("<ol>\n")
		}
	} else {
		out.WriteString("<ul>\n")
	}
	for _, it := range items {
		out.WriteString("<li>" + it.content.String() + "</li>\n")
	}
	if ordered {
		out.WriteString("</ol>\n")
	} else {
		out.WriteString("</ul>\n")
	}
	return out.String(), i
}

func listItemText(s string) string {
	if m := ulRe.FindString(s); m != "" {
		return s[len(m):]
	}
	if m := olRe.FindString(s); m != "" {
		return s[len(m):]
	}
	return s
}
