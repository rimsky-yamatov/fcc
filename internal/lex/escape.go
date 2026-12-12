package lex

// escape decodes the escape sequence whose first byte (after the backslash)
// is at s[i]. It returns the value and the index of the next unread byte.
func escape(s []byte, i int) (int, int, bool) {
	if i >= len(s) {
		return 0, i, false
	}
	c := s[i]
	i++
	switch c {
	case 'n':
		return '\n', i, true
	case 't':
		return '\t', i, true
	case 'r':
		return '\r', i, true
	case 'a':
		return 7, i, true
	case 'b':
		return 8, i, true
	case 'f':
		return 12, i, true
	case 'v':
		return 11, i, true
	case 'e':
		return 27, i, true
	case '\\', '\'', '"', '?':
		return int(c), i, true
	case 'x':
		v, n := 0, 0
		for i < len(s) && hexVal(s[i]) >= 0 {
			v = v*16 + hexVal(s[i])
			i++
			n++
		}
		return v, i, n > 0
	}
	if c >= '0' && c <= '7' {
		v := int(c - '0')
		for n := 1; n < 3 && i < len(s) && s[i] >= '0' && s[i] <= '7'; n++ {
			v = v*8 + int(s[i]-'0')
			i++
		}
		return v, i, true
	}
	return 0, i, false
}
