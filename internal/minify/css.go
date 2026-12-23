package minify

import (
	"regexp"
	"strings"
)

var (
	cssSpaceRe = regexp.MustCompile(`\s+`)
	cssPunctRe = regexp.MustCompile(`\s*([{};,>])\s*`)
	cssColonRe = regexp.MustCompile(`:\s+`)
	cssBangRe  = regexp.MustCompile(`!\s+`)
)

func minifyCSS(src string) string {
	src = stripCSSComments(src)
	var out, buf strings.Builder

	flush := func() {
		if buf.Len() == 0 {
			return
		}
		out.WriteString(minifyCSSSegment(buf.String()))
		buf.Reset()
	}

	for i := 0; i < len(src); {
		c := src[i]
		if c == '"' || c == '\'' {
			flush()
			start := i
			quote := c
			i++
			for i < len(src) {
				if src[i] == '\\' {
					i += 2
					continue
				}
				if src[i] == quote {
					i++
					break
				}
				i++
			}
			if i > len(src) {
				i = len(src)
			}
			out.WriteString(src[start:i])
			continue
		}
		buf.WriteByte(c)
		i++
	}
	flush()
	return out.String()
}

func stripCSSComments(src string) string {
	var out strings.Builder
	for i := 0; i < len(src); {
		c := src[i]
		if c == '"' || c == '\'' {
			quote := c
			out.WriteByte(c)
			i++
			for i < len(src) {
				out.WriteByte(src[i])
				if src[i] == '\\' && i+1 < len(src) {
					i++
					out.WriteByte(src[i])
					i++
					continue
				}
				if src[i] == quote {
					i++
					break
				}
				i++
			}
			continue
		}
		if c == '/' && i+1 < len(src) && src[i+1] == '*' {
			i += 2
			for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			if i+1 < len(src) {
				i += 2
			} else {
				i = len(src)
			}
			continue
		}
		out.WriteByte(c)
		i++
	}
	return out.String()
}

func minifyCSSSegment(s string) string {
	s = cssSpaceRe.ReplaceAllString(s, " ")
	s = cssPunctRe.ReplaceAllString(s, "$1")
	s = cssColonRe.ReplaceAllString(s, ":")
	s = cssBangRe.ReplaceAllString(s, "!")
	s = strings.ReplaceAll(s, ";}", "}")
	return s
}
