package main

import (
	"fmt"
	"math"
)

type Expr struct {
	Op    Token
	Left  *Expr
	Right *Expr
}

func (e *Expr) String() string {
	if e == nil {
		return ""
	}

	if e.Left == nil && e.Right == nil {
		return e.Op.String()
	}

	return fmt.Sprintf("(%s %s %s)", e.Left, e.Op, e.Right)
}

func (e *Expr) Eval() *Expr {
	if e == nil {
		return nil
	}

	if e.Left == nil && e.Right == nil {
		return e
	}

	left := e.Left.Eval()
	right := e.Right.Eval()

	switch e.Op.Kind {
	case Plus:
		return &Expr{Op: Token{Kind: Number, Value: left.Op.Value + right.Op.Value}}
	case Minus:
		return &Expr{Op: Token{Kind: Number, Value: left.Op.Value - right.Op.Value}}
	case Mul:
		return &Expr{Op: Token{Kind: Number, Value: left.Op.Value * right.Op.Value}}
	case Div:
		return &Expr{Op: Token{Kind: Number, Value: left.Op.Value / right.Op.Value}}
	case Pow:
		return &Expr{Op: Token{Kind: Number, Value: math.Pow(left.Op.Value, right.Op.Value)}}
	default:
		return nil
	}
}

func Pratt(tokens []Token) *Expr {
	var parse func(int) *Expr

	parse = func(limit int) *Expr {
		left := &Expr{Op: tokens[0]}
		tokens = tokens[1:]

		for len(tokens) > 0 {
			// Special case: unary minus.
			if tokens[0].Kind == Number && left.Op.Kind == Minus {
				left = &Expr{Op: tokens[0]}
				left.Op.Value = -left.Op.Value
				tokens = tokens[1:]

				if len(tokens) == 0 {
					break
				}
			}

			op := tokens[0]

			if op.Prec() <= limit {
				return left
			}

			tokens = tokens[1:]
			right := parse(op.FinalPrec())

			left = &Expr{Op: op, Left: left, Right: right}
		}

		return left
	}

	return parse(0)
}
