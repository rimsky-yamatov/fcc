package lex

// scanString scans a string literal starting at the opening quote s[i].
func scanString(file string, s []byte, lines []int, i int) (Token, int, error) {
	start := i
	i++
	var buf []byte
	for {
		if i >= len(s) || s[i] == '\n' {
			return Token{}, i, &Error{file, lines[start], "unterminated string literal"}
		}
		if s[i] == '"' {
			break
		}
		if s[i] == '\\' {
			v, ni, ok := escape(s, i+1)
			if !ok {
				return Token{}, i, &Error{file, lines[i], "invalid escape sequence"}
			}
			buf = append(buf, byte(v))
			i = ni
			continue
		}
		buf = append(buf, s[i])
		i++
	}
	return Token{Kind: String, Str: buf, Text: string(s[start : i+1])}, i + 1, nil
}

// scanChar scans a character constant starting at the opening quote s[i].
func scanChar(file string, s []byte, lines []int, i int) (Token, int, error) {
	start := i
	i++
	var vals []int
	for {
		if i >= len(s) || s[i] == '\n' {
			return Token{}, i, &Error{file, lines[start], "unterminated character constant"}
		}
		if s[i] == '\'' {
			break
		}
		if s[i] == '\\' {
			v, ni, ok := escape(s, i+1)
			if !ok {
				return Token{}, i, &Error{file, lines[i], "invalid escape sequence"}
			}
			vals = append(vals, v)
			i = ni
			continue
		}
		vals = append(vals, int(s[i]))
		i++
	}
	if len(vals) == 0 {
		return Token{}, i, &Error{file, lines[start], "empty character constant"}
	}
	var val int64
	if len(vals) == 1 {
		val = int64(int8(vals[0]))
	} else {
		for _, v := range vals {
			val = val<<8 | int64(v&0xff)
		}
	}
	return Token{Kind: Char, Val: val, Text: string(s[start : i+1])}, i + 1, nil
}
