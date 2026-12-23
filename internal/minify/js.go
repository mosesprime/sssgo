package minify

import "strings"

type jsKind int

const (
	jsIdent jsKind = iota
	jsNumber
	jsString
	jsTemplate
	jsRegex
	jsPunct
)

type jsToken struct {
	kind    jsKind
	text    string
	newline bool
}

func minifyJS(src string) string {
	tokens := tokenizeJS(src)
	var out strings.Builder
	var prev *jsToken
	for i := range tokens {
		tok := &tokens[i]
		if prev != nil {
			if tok.newline {
				out.WriteByte('\n')
			} else if needsJSSpace(prev, tok) {
				out.WriteByte(' ')
			}
		}
		out.WriteString(tok.text)
		prev = tok
	}
	return out.String()
}

func tokenizeJS(src string) []jsToken {
	var tokens []jsToken
	i, n := 0, len(src)
	newline := false

	appendTok := func(kind jsKind, text string) {
		tokens = append(tokens, jsToken{kind: kind, text: text, newline: newline})
		newline = false
	}

	for i < n {
		c := src[i]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' || c == '\v' {
			if c == '\n' || c == '\r' {
				newline = true
			}
			i++
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '/' {
			i += 2
			for i < n && src[i] != '\n' && src[i] != '\r' {
				i++
			}
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '*' {
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				if src[i] == '\n' || src[i] == '\r' {
					newline = true
				}
				i++
			}
			if i+1 < n {
				i += 2
			} else {
				i = n
			}
			continue
		}
		if c == '"' || c == '\'' {
			start := i
			quote := c
			i++
			for i < n {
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
			if i > n {
				i = n
			}
			appendTok(jsString, src[start:i])
			continue
		}
		if c == '`' {
			start := i
			i = scanTemplate(src, i)
			appendTok(jsTemplate, src[start:i])
			continue
		}
		if c == '/' && regexAllowed(tokens) {
			start := i
			i = scanRegex(src, i)
			appendTok(jsRegex, src[start:i])
			continue
		}
		if isDigit(c) || (c == '.' && i+1 < n && isDigit(src[i+1])) {
			start := i
			i = scanNumber(src, i)
			appendTok(jsNumber, src[start:i])
			continue
		}
		if isIdentStart(c) {
			start := i
			i++
			for i < n && isIdentPart(src[i]) {
				i++
			}
			appendTok(jsIdent, src[start:i])
			continue
		}
		op := matchPunct(src[i:])
		appendTok(jsPunct, op)
		i += len(op)
	}
	return tokens
}

func regexAllowed(tokens []jsToken) bool {
	if len(tokens) == 0 {
		return true
	}
	prev := tokens[len(tokens)-1]
	switch prev.kind {
	case jsIdent:
		switch prev.text {
		case "return", "typeof", "case", "in", "of", "new", "delete", "void", "throw", "else", "do", "yield", "await", "instanceof":
			return true
		}
		return false
	case jsNumber, jsString, jsTemplate, jsRegex:
		return false
	case jsPunct:
		switch prev.text {
		case ")", "]", "}", "++", "--":
			return false
		}
		return true
	}
	return true
}

func scanRegex(src string, i int) int {
	n := len(src)
	i++
	inClass := false
	for i < n {
		c := src[i]
		if c == '\\' {
			if i+1 < n {
				i += 2
			} else {
				i = n
			}
			continue
		}
		if c == '[' {
			inClass = true
			i++
			continue
		}
		if c == ']' {
			inClass = false
			i++
			continue
		}
		if c == '/' && !inClass {
			i++
			break
		}
		if c == '\n' || c == '\r' {
			break
		}
		i++
	}
	for i < n && isIdentPart(src[i]) {
		i++
	}
	return i
}

func scanTemplate(src string, i int) int {
	n := len(src)
	i++
	for i < n {
		c := src[i]
		if c == '\\' {
			if i+1 < n {
				i += 2
			} else {
				i = n
			}
			continue
		}
		if c == '`' {
			i++
			break
		}
		if c == '$' && i+1 < n && src[i+1] == '{' {
			i += 2
			i = scanTemplateExpr(src, i)
			continue
		}
		i++
	}
	return i
}

func scanTemplateExpr(src string, i int) int {
	n := len(src)
	depth := 1
	for i < n && depth > 0 {
		c := src[i]
		switch c {
		case '{':
			depth++
			i++
		case '}':
			depth--
			i++
		case '"', '\'':
			quote := c
			i++
			for i < n {
				if src[i] == '\\' {
					if i+1 < n {
						i += 2
					} else {
						i = n
					}
					continue
				}
				if src[i] == quote {
					i++
					break
				}
				i++
			}
		case '`':
			i = scanTemplate(src, i)
		case '/':
			if i+1 < n && src[i+1] == '/' {
				i += 2
				for i < n && src[i] != '\n' && src[i] != '\r' {
					i++
				}
			} else if i+1 < n && src[i+1] == '*' {
				i += 2
				for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
					i++
				}
				if i+1 < n {
					i += 2
				} else {
					i = n
				}
			} else {
				i++
			}
		default:
			i++
		}
	}
	return i
}

func scanNumber(src string, i int) int {
	n := len(src)
	if src[i] == '0' && i+1 < n && (src[i+1] == 'x' || src[i+1] == 'X' || src[i+1] == 'b' || src[i+1] == 'B' || src[i+1] == 'o' || src[i+1] == 'O') {
		i += 2
		for i < n && (isHexDigit(src[i]) || src[i] == '_') {
			i++
		}
		if i < n && src[i] == 'n' {
			i++
		}
		return i
	}
	for i < n && (isDigit(src[i]) || src[i] == '_') {
		i++
	}
	if i < n && src[i] == '.' {
		i++
		for i < n && (isDigit(src[i]) || src[i] == '_') {
			i++
		}
	}
	if i < n && (src[i] == 'e' || src[i] == 'E') {
		i++
		if i < n && (src[i] == '+' || src[i] == '-') {
			i++
		}
		for i < n && (isDigit(src[i]) || src[i] == '_') {
			i++
		}
	}
	if i < n && src[i] == 'n' {
		i++
	}
	return i
}

var jsPuncts = []string{
	">>>=", "...", "===", "!==", ">>>", "**=", "<<=", ">>=", "&&=", "||=", "??=",
	"=>", "==", "!=", "<=", ">=", "&&", "||", "??", "?.", "++", "--",
	"+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<", ">>", "**",
}

func matchPunct(s string) string {
	for _, op := range jsPuncts {
		if strings.HasPrefix(s, op) {
			return op
		}
	}
	return s[:1]
}

func needsJSSpace(prev, cur *jsToken) bool {
	if prev == nil || cur == nil {
		return false
	}
	p := prev.text[len(prev.text)-1]
	c := cur.text[0]
	if isIdentPart(p) && isIdentPart(c) {
		return true
	}
	if prev.kind == jsRegex && cur.kind == jsIdent {
		return true
	}
	if isDigit(p) && c == '.' {
		return true
	}
	if p == '.' && c == '.' {
		return true
	}
	if p == '+' && c == '+' {
		return true
	}
	if p == '-' && c == '-' {
		return true
	}
	if p == '/' && (c == '/' || c == '*') {
		return true
	}
	if p == '<' && c == '!' {
		return true
	}
	if p == '?' && (c == '?' || c == '.') {
		return true
	}
	if p == '=' && c == '>' {
		return true
	}
	return false
}

func isIdentStart(c byte) bool {
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c >= 0x80
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || isDigit(c)
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isHexDigit(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}
