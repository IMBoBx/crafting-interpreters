package token

type TokenType int

const (
	// single character tokens
	LPAREN = iota
	RPAREN
	LCURLY
	RCURLY
	COMMA
	DOT
	MINUS
	PLUS
	SEMI
	SLASH
	STAR

	// one or two character tokens
	BANG
	BANG_EQUAL
	EQUAL
	EQUAL_EQUAL
	GREATER
	GREATER_EQUAL
	LESS
	LESS_EQUAL

	// literals
	IDENTIFIER
	STRING
	NUMBER

	// keywords
	AND
	CLASS
	ELSE
	FALSE
	FUNC
	FOR
	IF
	NIL
	OR 
	PRINT
	RETURN
	SUPER
	THIS
	TRUE
	LET
	WHILE

	EOF
)
