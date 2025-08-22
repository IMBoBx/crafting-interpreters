package token

import "fmt"

type Token struct {
	Type    TokenType
	Lexeme  string
	Literal any
	Line    int
}

func New(Type TokenType, Lexeme string, Literal any, Line int) *Token {
	return &Token{Type, Lexeme, Literal, Line}
}

func (t *Token) String() string {
	return fmt.Sprintf("%v %s %v", t.Type, t.Lexeme, t.Literal);
}

