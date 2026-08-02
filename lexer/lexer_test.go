package lexer

import (
	"testing"
	"tinylang/token"
)

func TestNextToken(t *testing.T) {
	tt := []struct {
		id        int
		input     string
		expTokens []token.Token
	}{
		{
			id:    1,
			input: "0",
			expTokens: []token.Token{
				token.NewToken(token.INT, "0"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    2,
			input: "2",
			expTokens: []token.Token{
				token.NewToken(token.INT, "2"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    3,
			input: "10",
			expTokens: []token.Token{
				token.NewToken(token.INT, "10"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    4,
			input: "100		",
			expTokens: []token.Token{
				token.NewToken(token.INT, "100"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    5,
			input: " 	100 	",
			expTokens: []token.Token{
				token.NewToken(token.INT, "100"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    6,
			input: "+",
			expTokens: []token.Token{
				token.NewToken(token.PLUS, "+"),
			},
		},
		{
			id:    7,
			input: "-",
			expTokens: []token.Token{
				token.NewToken(token.MINUS, "-"),
			},
		},
		{
			id:    8,
			input: "*",
			expTokens: []token.Token{
				token.NewToken(token.ASTERISK, "*"),
			},
		},
		{
			id:    9,
			input: "/",
			expTokens: []token.Token{
				token.NewToken(token.SLASH, "/"),
			},
		},
		{
			id:    10,
			input: "100 + 2",
			expTokens: []token.Token{
				token.NewToken(token.INT, "100"),
				token.NewToken(token.PLUS, "+"),
				token.NewToken(token.INT, "2"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    11,
			input: "100 - 2",
			expTokens: []token.Token{
				token.NewToken(token.INT, "100"),
				token.NewToken(token.MINUS, "-"),
				token.NewToken(token.INT, "2"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    12,
			input: "100 * 2",
			expTokens: []token.Token{
				token.NewToken(token.INT, "100"),
				token.NewToken(token.ASTERISK, "*"),
				token.NewToken(token.INT, "2"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    13,
			input: "100 / 2",
			expTokens: []token.Token{
				token.NewToken(token.INT, "100"),
				token.NewToken(token.SLASH, "/"),
				token.NewToken(token.INT, "2"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    14,
			input: "(",
			expTokens: []token.Token{
				token.NewToken(token.LPAREN, "("),
			},
		},
		{
			id:    15,
			input: ")",
			expTokens: []token.Token{
				token.NewToken(token.RPAREN, ")"),
			},
		},
		{
			id:    16,
			input: "(100 / 2)",
			expTokens: []token.Token{
				token.NewToken(token.LPAREN, "("),
				token.NewToken(token.INT, "100"),
				token.NewToken(token.SLASH, "/"),
				token.NewToken(token.INT, "2"),
				token.NewToken(token.RPAREN, ")"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    17,
			input: "10 * (2 / 2)",
			expTokens: []token.Token{
				token.NewToken(token.INT, "10"),
				token.NewToken(token.ASTERISK, "*"),
				token.NewToken(token.LPAREN, "("),
				token.NewToken(token.INT, "2"),
				token.NewToken(token.SLASH, "/"),
				token.NewToken(token.INT, "2"),
				token.NewToken(token.RPAREN, ")"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    18,
			input: ";",
			expTokens: []token.Token{
				token.NewToken(token.SEMI_COLON, ";"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    19,
			input: "10 * (2 / 2);",
			expTokens: []token.Token{
				token.NewToken(token.INT, "10"),
				token.NewToken(token.ASTERISK, "*"),
				token.NewToken(token.LPAREN, "("),
				token.NewToken(token.INT, "2"),
				token.NewToken(token.SLASH, "/"),
				token.NewToken(token.INT, "2"),
				token.NewToken(token.RPAREN, ")"),
				token.NewToken(token.SEMI_COLON, ";"),
				token.NewToken(token.EOF, ""),
			},
		},
		{
			id:    20,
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
				t.Errorf("Expected token %q but got %q in the test id %d", exp, got, tc.id)
			}
		}

	}
}
