package parse

import (
	"strconv"
	"strings"

	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// numberConst converts an integer literal token into a constant expression.
func (p *parser) numberConst(t lex.Token) *ast.Expr {
	text := t.Text
	lower := strings.ToLower(text)
	hex := strings.HasPrefix(lower, "0x")
	if !hex && (strings.ContainsAny(lower, ".") || strings.Contains(lower, "e")) || strings.Contains(lower, "p") && hex {
		p.fail(t, "floating-point constants are not supported")
	}
	digits := strings.TrimRight(lower, "ul")
	suffix := lower[len(digits):]
	unsignedSuffix := strings.Contains(suffix, "u")
	longSuffix := strings.Contains(suffix, "l")
	base := 10
	switch {
	case hex:
		digits = digits[2:]
		base = 16
	case strings.HasPrefix(digits, "0b"):
		digits = digits[2:]
		base = 2
	case len(digits) > 1 && digits[0] == '0':
		digits = digits[1:]
		base = 8
	}
	v, err := strconv.ParseUint(digits, base, 64)
	if err != nil {
		p.fail(t, "invalid integer constant '%s'", text)
	}
	decimal := base == 10
	var typ *types.Type
	switch {
	case !longSuffix && !unsignedSuffix && v <= 0x7fffffff:
		typ = types.IntT
	case !longSuffix && !decimal && v <= 0xffffffff, !longSuffix && unsignedSuffix && v <= 0xffffffff:
		typ = types.UIntT
	case !unsignedSuffix && v <= 0x7fffffffffffffff:
		typ = types.LongT
	default:
		typ = types.ULongT
	}
	return &ast.Expr{Op: ast.ENum, Type: typ, Val: int64(v), Line: t.Line}
}
