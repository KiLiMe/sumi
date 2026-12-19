package tools

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"strconv"
	"strings"
)

func calculate(s string) (string, error) {
	if len(s) > 4096 || strings.Contains(s, "//") || strings.Contains(s, "/*") {
		return "", invalid
	}
	expr, err := parser.ParseExpr(s)
	if err != nil {
		return "", invalid
	}
	n := evaluate(expr)
	if math.IsInf(n, 0) || math.IsNaN(n) {
		return "", invalid
	}
	return strconv.FormatFloat(n, 'g', -1, 64), nil
}

func evaluate(expr ast.Expr) float64 {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return evaluate(e.X)
	case *ast.BasicLit:
		if e.Kind == token.INT || e.Kind == token.FLOAT {
			if n, err := strconv.ParseFloat(e.Value, 64); err == nil {
				return n
			}
		}
	case *ast.UnaryExpr:
		switch e.Op {
		case token.ADD:
			return evaluate(e.X)
		case token.SUB:
			return -evaluate(e.X)
		}
	case *ast.BinaryExpr:
		x, y := evaluate(e.X), evaluate(e.Y)
		if math.IsInf(x, 0) || math.IsInf(y, 0) {
			return math.NaN()
		}
		switch e.Op {
		case token.ADD:
			return x + y
		case token.SUB:
			return x - y
		case token.MUL:
			return x * y
		case token.QUO:
			return x / y
		case token.REM:
			return math.Mod(x, y)
		}
	}
	return math.NaN()
}
