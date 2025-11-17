package lexer

import (
	"regexp"
	"strings"
)

type Lexer struct {
	source   string
	position int
	line     int
	tokens   []Token
}

func NewLexer(source string) *Lexer {
	return &Lexer{
		source:   source,
		position: 0,
		line:     1,
		tokens:   make([]Token, 0),
	}
}

func (l *Lexer) Tokenize() []Token {
	// Updated patterns with multi-character operators first
	patterns := []struct {
		pattern *regexp.Regexp
		handler func(string)
	}{
		{regexp.MustCompile(`^//.*`), l.handleComment},
		{regexp.MustCompile(`^"[^"]*"`), l.handleString},
		{regexp.MustCompile(`^!=`), l.handleOperator},  // != before single !
		{regexp.MustCompile(`^==`), l.handleOperator},  // == before single =
		{regexp.MustCompile(`^<=`), l.handleOperator},  // <= before single <
		{regexp.MustCompile(`^>=`), l.handleOperator},  // >= before single >
		{regexp.MustCompile(`^\+=`), l.handleOperator}, // += before single +
		{regexp.MustCompile(`^\-=`), l.handleOperator}, // -= before single -
		{regexp.MustCompile(`^\*=`), l.handleOperator}, // *= before single *
		{regexp.MustCompile(`^/=`), l.handleOperator},  // /= before single /
		{regexp.MustCompile(`^\d+`), l.handleNumber},
		{regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*`), l.handleIdentifier},
		{regexp.MustCompile(`^[=!<>+\-*/]`), l.handleOperator}, // Single char operators
		{regexp.MustCompile(`^[{}();]`), l.handlePunctuation},
		{regexp.MustCompile(`^\s+`), l.handleWhitespace},
	}

	for l.position < len(l.source) {
		matched := false
		for _, p := range patterns {
			if match := p.pattern.FindString(l.source[l.position:]); match != "" {
				p.handler(match)
				l.position += len(match)
				matched = true
				break
			}
		}

		if !matched {
			char := string(l.source[l.position])
			panic("Lexer error: unexpected character '" + char + "' at line " + string(rune(l.line)))
		}
	}

	l.tokens = append(l.tokens, Token{EOF, "", l.line})
	return l.tokens
}

func (l *Lexer) handleComment(match string) {
	// Comments are skipped - no token created
}

func (l *Lexer) handleString(match string) {
	l.tokens = append(l.tokens, Token{STRING, match, l.line})
}

func (l *Lexer) handleNumber(match string) {
	l.tokens = append(l.tokens, Token{NUMBER, match, l.line})
}

func (l *Lexer) handleIdentifier(match string) {
	keywords := map[string]bool{
		"int": true, "string": true, "while": true, "if": true, "else": true,
	}

	if keywords[match] {
		l.tokens = append(l.tokens, Token{KEYWORD, match, l.line})
	} else {
		l.tokens = append(l.tokens, Token{IDENTIFIER, match, l.line})
	}
}

func (l *Lexer) handleOperator(match string) {
	l.tokens = append(l.tokens, Token{OPERATOR, match, l.line})
}

func (l *Lexer) handlePunctuation(match string) {
	l.tokens = append(l.tokens, Token{PUNCTUATION, match, l.line})
}

func (l *Lexer) handleWhitespace(match string) {
	l.line += strings.Count(match, "\n")
}
