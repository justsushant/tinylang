package lexer

import (
	"testing"
	"tinylang/token"
)

func TestNextToken(t *testing.T) {
	tt := []struct {
		input     string
		expTokens []token.Token
	}{
		{
			input: "0",
			expTokens: []token.Token{
				token.NewToken(token.INT, "0"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			input: "2",
			expTokens: []token.Token{
				token.NewToken(token.INT, "2"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			input: "10",
			expTokens: []token.Token{
				token.NewToken(token.INT, "10"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			input: "100 ",
			expTokens: []token.Token{
				token.NewToken(token.INT, "100"),
				token.NewToken(token.WHITESPACE, " "),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			input: "100		",
			expTokens: []token.Token{
				token.NewToken(token.INT, "100"),
				token.NewToken(token.WHITESPACE, "		"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			input: "_",
			expTokens: []token.Token{
				token.NewToken(token.ILLEGAL, "_"),

				token.NewToken(token.EOF, ""),
			},
		},
	}

	for _, tc := range tt {
		l := New(tc.input)

		for _, exp := range tc.expTokens {
			got := l.NextToken()

			if got != exp {
				t.Errorf("Expected token %q but got %q", exp, got)
			}
		}

	}
}
