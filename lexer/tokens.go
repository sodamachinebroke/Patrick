package lexer

import "fmt"

type TokenType int

const (
	KEYWORD TokenType = iota
	IDENTIFIER
	NUMBER
	STRING
	OPERATOR
	PUNCTUATION
	EOF
)

func (t TokenType) String() string {
	return [...]string{"KEYWORD",
		"IDENTIFIER",
		"NUMBER",
		"STRING",
		"OPERATOR",
		"PUNCTUATION",
		"EOF"}[t]
}

type Token struct {
	Type  TokenType
	Value string
	Line  int
}

func (t Token) String() string {
	return fmt.Sprintf("Token(%s, '%s', line %d)", t.Type, t.Value, t.Line)
}
