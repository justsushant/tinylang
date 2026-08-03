package lexer

import "tinylang/token"

const EOF = byte(0)

type Lexer struct {
	input        string
	position     int  // current position in input (points to current char)
	readPosition int  // current reading position in input (after current char)
	ch           byte // current char under examination
}

func New(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

// INFO: methods with read prefix advance the current position to next token
func (l *Lexer) NextToken() token.Token {
	var t token.Token

	l.skipWhitespace()

	switch {
	case l.isInteger(l.ch):
		d := l.readInteger()
		t = token.NewToken(token.INT, d)
	case l.isOperator(l.ch):
		kind, literal := l.readOperator()
		t = token.NewToken(kind, literal)
	case l.isSemiColon(l.ch):
		sc := l.readSemiColon()
		t = token.NewToken(token.SEMI_COLON, sc)
	case l.isEOF(l.ch):
		t = token.NewToken(token.EOF, "")
	default:
		t = token.NewToken(token.ILLEGAL, string(l.ch))
		l.readChar()
	}

	return t
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = EOF
	} else {
		l.ch = l.input[l.readPosition]
	}

	l.position = l.readPosition
	l.readPosition += 1
}

func (l *Lexer) peekChar() byte {
	if l.readPosition >= len(l.input) {
		return EOF
	} else {
		return l.input[l.readPosition]
	}
}

func (l *Lexer) skipWhitespace() {
	for l.isWhitespace(l.ch) {
		l.readChar()
	}
}

func (l *Lexer) isWhitespace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n'
}

func (l *Lexer) isInteger(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

func (l *Lexer) readInteger() string {
	position := l.position
	for l.isInteger(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}

func (l *Lexer) isOperator(ch byte) bool {
	switch ch {
	case '+', '-', '*', '/', '(', ')':
		return true
	default:
		return false
	}
}

func (l *Lexer) readOperator() (token.TokenKind, string) {
	var kind token.TokenKind
	var literal string

	switch l.ch {
	case '+':
		kind, literal = token.PLUS, "+"
	case '-':
		kind, literal = token.MINUS, "-"
	case '*':
		kind, literal = token.ASTERISK, "*"
	case '/':
		kind, literal = token.SLASH, "/"
	case '(':
		kind, literal = token.LPAREN, "("
	case ')':
		kind, literal = token.RPAREN, ")"
	}

	l.readChar()
	return kind, literal
}

func (l *Lexer) isSemiColon(ch byte) bool {
	return ch == ';'
}

func (l *Lexer) readSemiColon() string {
	sc := l.ch
	l.readChar()
	return string(sc)
}

func (l *Lexer) isEOF(ch byte) bool {
	return ch == EOF
}
