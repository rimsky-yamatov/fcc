package lex

var puncts3 = []string{"<<=", ">>=", "..."}

var puncts2 = []string{
	"->", "++", "--", "<<", ">>", "<=", ">=", "==", "!=", "&&", "||",
	"*=", "/=", "%=", "+=", "-=", "&=", "^=", "|=", "##",
}

const puncts1 = "[](){}.&*+-~!/%<>^|?:;=,#"

// punctAt returns the longest punctuator starting at s[i], or "".
func punctAt(s []byte, i int) string {
	rest := s[i:]
	if len(rest) >= 3 {
		for _, p := range puncts3 {
			if string(rest[:3]) == p {
				return p
			}
		}
	}
	if len(rest) >= 2 {
		for _, p := range puncts2 {
			if string(rest[:2]) == p {
				return p
			}
		}
	}
	for k := 0; k < len(puncts1); k++ {
		if puncts1[k] == rest[0] {
			return string(rest[:1])
		}
	}
	return ""
}
