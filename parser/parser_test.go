package parser

import (
	"testing"
	"tinylang/token"
)

type MockTokenSource struct {
	tokens  []token.Token
	counter int
}

func (ml *MockTokenSource) NextToken() token.Token {
	if ml.counter >= len(ml.tokens) {
		return token.NewToken(token.EOF, "")
	}

	tok := ml.tokens[ml.counter]
	ml.counter++
	return tok
}

func TestIntegerLiteralExpression(t *testing.T) {
	tt := []struct {
		id              int
		inputTokens     []token.Token
		expOutputString string
	}{
		{
			id: 1,
			inputTokens: []token.Token{
				token.NewToken(token.INT, "42"),
				token.NewToken(token.EOF, ""),
			},
			expOutputString: "42",
		},
	}

	for _, tc := range tt {
		mtc := &MockTokenSource{
			tokens:  tc.inputTokens,
			counter: 0,
		}

		p := New(mtc)
		gotOut := p.ParseProgram()

		if gotOut.String() != tc.expOutputString {
			t.Errorf("Expected %q, but got %q for test id %d", tc.expOutputString, gotOut.String(), tc.id)
		}
	}

}
