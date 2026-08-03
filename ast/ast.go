package ast

type Node interface {
	TokenLiteral() string
	String() string
}

type Expression interface {
	Node
	expressionNode()
}

type Program struct {
	Expression Expression
}

func (p *Program) TokenLiteral() string {
	if p.Expression != nil {
		return p.Expression.TokenLiteral()
	} else {
		return ""
	}
}

func (p *Program) String() string {
	if p.Expression != nil {
		return p.Expression.String()
	} else {
		return ""
	}
}
