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
type infixParseFn func(left ast.Expression) ast.Expression

type Parser struct {
	lexer TokenSource

	curToken  token.Token
	peekToken token.Token

	prefixParseFns map[token.TokenKind]prefixParseFn
	infixParseFn   map[token.TokenKind]infixParseFn
}

func New(lexer TokenSource) *Parser {
	p := &Parser{
		lexer: lexer,
	}

	p.nextToken()
	p.nextToken()

	p.prefixParseFns = map[token.TokenKind]prefixParseFn{}
	p.registerPrefixFn(token.INT, p.parseIntegerLiteral)

	p.infixParseFn = map[token.TokenKind]infixParseFn{}
	p.registerInfixFn(token.PLUS, p.parseInfixExpression)
	p.registerInfixFn(token.MINUS, p.parseInfixExpression)
	p.registerInfixFn(token.ASTERISK, p.parseInfixExpression)
	p.registerInfixFn(token.SLASH, p.parseInfixExpression)

	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}

	for !p.curTokenIs(token.EOF) {
		expr := p.parseExpression(LOWEST)
		program.Expression = expr
		p.nextToken()
	}

	return program
}

func (p *Parser) parseExpression(precedence int) ast.Expression {
	prefixFn, ok := p.prefixParseFns[p.curToken.Kind]
	if !ok {
		return nil
	}

	left := prefixFn()

	for precedence < p.peekPrecedence() {
		p.nextToken()

		infixFn, ok := p.infixParseFn[p.curToken.Kind]
		if !ok {
			return nil
		}

		left = infixFn(left)
	}

	return left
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

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	ie := &ast.InfixExpression{
		Token:    p.curToken,
		Left:     left,
		Operator: p.curToken.Literal,
	}

	opPrecedence := p.curPrecedence()
	p.nextToken()
	ie.Right = p.parseExpression(opPrecedence)
	return ie
}

func (p *Parser) curTokenIs(t token.TokenKind) bool {
	return p.curToken.Kind == t
}
func (p *Parser) peekTokenIs(t token.TokenKind) bool {
	return p.peekToken.Kind == t
}

func (p *Parser) curPrecedence() int {
	if p, ok := precedences[p.curToken.Kind]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) peekPrecedence() int {
	if p, ok := precedences[p.peekToken.Kind]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) registerPrefixFn(kind token.TokenKind, fn prefixParseFn) {
	p.prefixParseFns[kind] = fn
}

func (p *Parser) registerInfixFn(kind token.TokenKind, fn infixParseFn) {
	p.infixParseFn[kind] = fn
}
