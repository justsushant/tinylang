package parser

import (
	"log"
	"strconv"
	"tinylang/ast"
	"tinylang/token"
)

type TokenSource interface {
	NextToken() token.Token
}

type prefixParseFn func() ast.Expression

type Parser struct {
	lexer TokenSource

	curToken  token.Token
	peekToken token.Token

	prefixParseFns map[token.TokenKind]prefixParseFn
}

func New(lexer TokenSource) *Parser {
	p := &Parser{
		lexer: lexer,
	}

	p.nextToken()
	p.nextToken()

	p.prefixParseFns = map[token.TokenKind]prefixParseFn{}
	p.registerPrefixFn(token.INT, p.parseIntegerLiteral)

	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}

	for !p.curTokenIs(token.EOF) {
		expr := p.parseExpression()
		program.Expression = expr
		p.nextToken()
	}

	return program
}

func (p *Parser) parseExpression() ast.Expression {
	prefixFn, ok := p.prefixParseFns[p.curToken.Kind]

	if !ok {
		return nil
	}

	return prefixFn()
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	lit := &ast.IntegerLiteral{Token: p.curToken}
	value, err := strconv.ParseInt(p.curToken.Literal, 0, 64)
	if err != nil {
		log.Printf("could not parse %q as integer", p.curToken.Literal)
		return nil
	}
	lit.Value = value
	return lit
}

func (p *Parser) curTokenIs(t token.TokenKind) bool {
	return p.curToken.Kind == t
}
func (p *Parser) peekTokenIs(t token.TokenKind) bool {
	return p.peekToken.Kind == t
}

func (p *Parser) registerPrefixFn(kind token.TokenKind, fn prefixParseFn) {
	p.prefixParseFns[kind] = fn
}
