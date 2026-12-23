package minify

func minifyJSON(data []byte) []byte {
	out := make([]byte, 0, len(data))
	inString := false
	escaped := false
	for _, b := range data {
		if inString {
			out = append(out, b)
			if escaped {
				escaped = false
			} else if b == '\\' {
				escaped = true
			} else if b == '"' {
				inString = false
			}
			continue
		}
		switch b {
		case '"':
			inString = true
			out = append(out, b)
		case ' ', '\t', '\n', '\r':
			// drop
		default:
			out = append(out, b)
		}
	}
	return out
}
