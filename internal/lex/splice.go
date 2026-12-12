package lex

// splice removes backslash-newline sequences and records, for every byte of
// the result, the line it originated from.
func splice(src []byte) ([]byte, []int) {
	out := make([]byte, 0, len(src))
	lines := make([]int, 0, len(src)+1)
	line := 1
	for i := 0; i < len(src); i++ {
		c := src[i]
		if c == '\\' {
			j := i + 1
			if j < len(src) && src[j] == '\r' {
				j++
			}
			if j < len(src) && src[j] == '\n' {
				line++
				i = j
				continue
			}
		}
		out = append(out, c)
		lines = append(lines, line)
		if c == '\n' {
			line++
		}
	}
	lines = append(lines, line)
	return out, lines
}
