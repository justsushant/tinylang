package parser

import "tinylang/token"

const (
	LOWEST  = 1
	SUM     = 2 // + -
	PRODUCT = 3 // * /
)

var precedences = map[token.TokenKind]int{
	token.PLUS:     SUM,
	token.MINUS:    SUM,
	token.ASTERISK: PRODUCT,
	token.SLASH:    PRODUCT,
}
