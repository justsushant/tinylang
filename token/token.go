package token

type TokenKind string

type Token struct {
	Kind    TokenKind
	Literal string
}

func NewToken(kind TokenKind, literal string) Token {
	return Token{Kind: kind, Literal: literal}
}
