package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTokenize(t *testing.T) {
	rq := require.New(t)

	input := "1+2-3*4+5/6^7-8*9"
	act := Tokenize(input)

	exp := []Token{
		{Kind: Number, Value: 1},
		{Kind: Plus},
		{Kind: Number, Value: 2},
		{Kind: Minus},
		{Kind: Number, Value: 3},
		{Kind: Mul},
		{Kind: Number, Value: 4},
		{Kind: Plus},
		{Kind: Number, Value: 5},
		{Kind: Div},
		{Kind: Number, Value: 6},
		{Kind: Pow},
		{Kind: Number, Value: 7},
		{Kind: Minus},
		{Kind: Number, Value: 8},
		{Kind: Mul},
		{Kind: Number, Value: 9},
	}

	rq.Equal(exp, act)
}

func TestPratt(t *testing.T) {
	rq := require.New(t)

	// input := "1+2-3*4+5/6^7-8*9"
	tokens := []Token{
		{Kind: Number, Value: 1},
		{Kind: Plus},
		{Kind: Number, Value: 2},
		{Kind: Minus},
		{Kind: Number, Value: 3},
		{Kind: Mul},
		{Kind: Number, Value: 4},
		{Kind: Plus},
		{Kind: Number, Value: 5},
		{Kind: Div},
		{Kind: Number, Value: 6},
		{Kind: Pow},
		{Kind: Number, Value: 7},
		{Kind: Minus},
		{Kind: Number, Value: 8},
		{Kind: Mul},
		{Kind: Number, Value: 9},
	}

	act := Pratt(tokens)

	exp := &Expr{
		Op: Token{Kind: Minus},
		Left: &Expr{
			Op: Token{Kind: Plus},
			Left: &Expr{
				Op: Token{Kind: Minus},
				Left: &Expr{
					Op: Token{Kind: Plus},
					Left: &Expr{
						Op: Token{Kind: Number, Value: 1},
					},
					Right: &Expr{
						Op: Token{Kind: Number, Value: 2},
					},
				},
				Right: &Expr{
					Op: Token{Kind: Mul},
					Left: &Expr{
						Op: Token{Kind: Number, Value: 3},
					},
					Right: &Expr{
						Op: Token{Kind: Number, Value: 4},
					},
				},
			},
			Right: &Expr{
				Op: Token{Kind: Div},
				Left: &Expr{
					Op: Token{Kind: Number, Value: 5},
				},
				Right: &Expr{
					Op: Token{Kind: Pow},
					Left: &Expr{
						Op: Token{Kind: Number, Value: 6},
					},
					Right: &Expr{
						Op: Token{Kind: Number, Value: 7},
					},
				},
			},
		},
		Right: &Expr{
			Op: Token{Kind: Mul},
			Left: &Expr{
				Op: Token{Kind: Number, Value: 8},
			},
			Right: &Expr{
				Op: Token{Kind: Number, Value: 9},
			},
		},
	}

	rq.Equal(exp, act)
}

func TestRightAssoc(t *testing.T) {
	rq := require.New(t)

	input := "1^2^3+4"
	tokens := Tokenize(input)
	act := Pratt(tokens)

	exp := &Expr{
		Op: Token{Kind: Plus},
		Left: &Expr{
			Op: Token{Kind: Pow},
			Left: &Expr{
				Op: Token{Kind: Number, Value: 1},
			},
			Right: &Expr{
				Op: Token{Kind: Pow},
				Left: &Expr{
					Op: Token{Kind: Number, Value: 2},
				},
				Right: &Expr{
					Op: Token{Kind: Number, Value: 3},
				},
			},
		},
		Right: &Expr{
			Op: Token{Kind: Number, Value: 4},
		},
	}

	rq.Equal(exp, act)
}

func TestNegative(t *testing.T) {
	rq := require.New(t)

	input := "-1+-2"
	tokens := Tokenize(input)
	act := Pratt(tokens)

	exp := &Expr{
		Op: Token{Kind: Plus},
		Left: &Expr{
			Op: Token{Kind: Number, Value: -1},
		},
		Right: &Expr{
			Op: Token{Kind: Number, Value: -2},
		},
	}

	t.Logf("exp: %s", exp)
	t.Logf("act: %s", act)
	rq.Equal(exp, act)
}

func TestEvaluate(t *testing.T) {
	rq := require.New(t)

	input := "1+2-3*4+5/6^7-8*9"
	tokens := Tokenize(input)
	expr := Pratt(tokens)

	rq.InDelta(-80.99998214, expr.Eval().Op.Value, 0.000001)
}
