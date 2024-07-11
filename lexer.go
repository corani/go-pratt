package main

import "fmt"

type TokenKind string

const (
	Number TokenKind = "Number"
	Plus   TokenKind = "Plus"
	Minus  TokenKind = "Minus"
	Mul    TokenKind = "Mul"
	Div    TokenKind = "Div"
	Pow    TokenKind = "Pow"
)

type Token struct {
	Kind  TokenKind
	Value float64
}

func (t Token) String() string {
	switch t.Kind {
	case Number:
		return fmt.Sprintf("Number(%f)", t.Value)
	case Plus:
		return "Plus"
	case Minus:
		return "Minus"
	case Mul:
		return "Mul"
	case Div:
		return "Div"
	case Pow:
		return "Pow"
	default:
		return "Unknown"
	}
}

func (t Token) Prec() int {
	switch t.Kind {
	case Plus, Minus:
		return 1
	case Mul, Div:
		return 2
	case Pow:
		return 3
	default:
		return 0
	}
}

func (t Token) RightAssoc() bool {
	return t.Kind == Pow
}

func (t Token) FinalPrec() int {
	if t.RightAssoc() {
		return t.Prec() - 1
	}

	return t.Prec()
}

func Tokenize(input string) []Token {
	var tokens []Token

	for i := 0; i < len(input); i++ {
		var token Token

		switch input[i] {
		case '+':
			token.Kind = Plus
		case '-':
			token.Kind = Minus
		case '*':
			token.Kind = Mul
		case '/':
			token.Kind = Div
		case '^':
			token.Kind = Pow
		default:
			value := 0
			for i < len(input) && '0' <= input[i] && input[i] <= '9' {
				value = value*10 + int(input[i]-'0')
				i++
			}
			i--

			token.Kind = Number
			token.Value = float64(value)
		}

		tokens = append(tokens, token)
	}

	return tokens
}
