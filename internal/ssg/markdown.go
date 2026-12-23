package ssg

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

var (
	headingRe = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	hrRe      = regexp.MustCompile(`^(?:\*\s*){3,}$|^(?:-\s*){3,}$|^(?:_\s*){3,}$`)
	ulRe      = regexp.MustCompile(`^[-*+]\s+`)
	olRe      = regexp.MustCompile(`^\d+\.\s+`)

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
		line := strings.TrimSpace(lines[i])
		if line == "" {
			i++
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
		// Unordered List
		if ulRe.MatchString(line) {
			out.WriteString("<ul>\n")
			for i < len(lines) {
				t := strings.TrimSpace(lines[i])
				if !ulRe.MatchString(t) {
					break
				}
				item := ulRe.ReplaceAllString(t, "")
				out.WriteString("<li>" + renderInline(item) + "</li>\n")
				i++
			}
			out.WriteString("</ul>\n")
			continue
		}
		// Ordered List
		if olRe.MatchString(line) {
			out.WriteString("<ol>\n")
			for i < len(lines) {
				t := strings.TrimSpace(lines[i])
				if !olRe.MatchString(t) {
					break
				}
				item := olRe.ReplaceAllString(t, "")
				out.WriteString("<li>" + renderInline(item) + "</li>\n")
				i++
			}
			out.WriteString("</ol>\n")
			continue
		}
		// Paragraph
		var par []string
		for i < len(lines) {
			t := strings.TrimSpace(lines[i])
			if t == "" || headingRe.MatchString(t) || strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") || strings.HasPrefix(t, ">") || ulRe.MatchString(t) || olRe.MatchString(t) || hrRe.MatchString(t) {
				// if empty or another type of something
				break
			}
			par = append(par, t)
			i++
		}
		out.WriteString("<p>" + renderInline(strings.Join(par, " ")) + "</p>\n")
	}
	return out.String()
}

func renderInline(src string) string {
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
