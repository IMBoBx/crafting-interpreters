package lexer

import (
	"github.com/IMBoBx/crafting-interpreters/gorb"
	"github.com/IMBoBx/crafting-interpreters/gorb/token"
)

type Lexer struct {
	source  string
	tokens  []token.Token
	start   int
	current int
	line    int
}

func New(source string) *Lexer {
	return &Lexer{
		source:  source,
		tokens:  make([]token.Token, 0),
		start:   0,
		current: 0,
		line:    1,
	}
}

func (l *Lexer) ScanTokens() []token.Token {
	for !l.isAtEnd() {
		l.start = l.current
		// l.ScanToken()
	}

	l.tokens = append(l.tokens, *token.New(token.EOF, "", nil, l.line))
	return l.tokens
}

func (l *Lexer) ScanToken() {
	c := l.advance()

	switch c {
	case '(':
		l.addToken(token.LPAREN, nil)
	case ')':
		l.addToken(token.RPAREN, nil)
	case '{':
		l.addToken(token.LCURLY, nil)
	case '}':
		l.addToken(token.RCURLY, nil)
	case ',':
		l.addToken(token.COMMA, nil)
	case '.':
		l.addToken(token.DOT, nil)
	case '-':
		l.addToken(token.MINUS, nil)
	case '+':
		l.addToken(token.PLUS, nil)
	case '*':
		l.addToken(token.STAR, nil)
	case '/':
		if l.match('/') {
			for l.peek() != '\n' && !l.isAtEnd() {
				l.advance()
			}
		} else {
			l.addToken(token.SLASH, nil)
		}
	case '!':
		if l.match('=') {
			l.addToken(token.BANG_EQUAL, nil)
		} else {
			l.addToken(token.BANG, nil)
		}
	case '=':
		if l.match('=') {
			l.addToken(token.EQUAL_EQUAL, nil)
		} else {
			l.addToken(token.EQUAL, nil)
		}
	case '>':
		if l.match('=') {
			l.addToken(token.GREATER_EQUAL, nil)
		} else {
			l.addToken(token.GREATER, nil)
		}
	case '<':
		if l.match('=') {
			l.addToken(token.LESS_EQUAL, nil)
		} else {
			l.addToken(token.LESS, nil)
		}
	case ' ':
	case '\r':
	case '\t':
	case '\n':
		l.line++

	case '"':
		l.string()

	default:
		gorb.Error(l.line, "Unexpected error")
	}

}

func (l *Lexer) string() {
	for l.peek() != '"' && !l.isAtEnd() {
		if l.peek() == '\n' {
			l.line++
		}
		l.advance()
	}

	if l.isAtEnd() {
		gorb.Error(l.line, "Unterminated string.")
		return
	}

	l.advance()

	value := l.source[l.start+1 : l.current-1]
	l.addToken(token.STRING, value)
}

func (l *Lexer) match(expected rune) bool {
	if l.isAtEnd() {
		return false
	}

	if rune(l.source[l.current]) != expected {
		return false
	}

	l.current++
	return true
}

func (l *Lexer) peek() rune {
	if l.isAtEnd() {
		return '\x00'
	}

	return rune(l.source[l.current])
}

func (l *Lexer) advance() rune {
	char := rune(l.source[l.current])
	l.current++
	return char
}

func (l *Lexer) addToken(type_ token.TokenType, literal any) {
	text := l.source[l.start:l.current]
	l.tokens = append(l.tokens, *token.New(type_, text, literal, l.line))
}

func (l *Lexer) isAtEnd() bool {
	return l.current >= len(l.source)
}
