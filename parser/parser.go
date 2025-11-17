package parser

import (
	"fmt"
	"patrick/lexer"
)

type Parser struct {
	tokens  []lexer.Token
	pos     int
	current lexer.Token
}

func NewParser(tokens []lexer.Token) *Parser {
	p := &Parser{tokens: tokens, pos: 0}
	if len(tokens) > 0 {
		p.current = tokens[0]
	}
	return p
}

func (p *Parser) next() {
	p.pos++
	if p.pos < len(p.tokens) {
		p.current = p.tokens[p.pos]
	} else {
		p.current = lexer.Token{Type: lexer.EOF, Value: "", Line: p.current.Line}
	}
}

func (p *Parser) expect(tokenType lexer.TokenType, value string) {
	if p.current.Type != tokenType || (value != "" && p.current.Value != value) {
		panic(fmt.Sprintf("Parser error: expected %s '%s', got %s '%s' at line %d",
			tokenType, value, p.current.Type, p.current.Value, p.current.Line))
	}
	p.next()
}

func (p *Parser) Parse() Program {
	statements := make([]ASTNode, 0)

	for p.current.Type != lexer.EOF {
		statements = append(statements, p.parseStatement())
	}

	return Program{Statements: statements}
}

func (p *Parser) parseStatement() ASTNode {
	switch p.current.Type {
	case lexer.KEYWORD:
		switch p.current.Value {
		case "int", "string":
			return p.parseVariableDeclaration()
		case "while":
			return p.parseWhileStatement()
		case "if":
			return p.parseIfStatement()
		default:
			panic(fmt.Sprintf("Unknown keyword: %s", p.current.Value))
		}
	case lexer.IDENTIFIER:
		// This handles assignments like: _msg = "success";
		return p.parseAssignmentStatement()
	default:
		panic(fmt.Sprintf("Unexpected token in statement: %s '%s' at line %d",
			p.current.Type, p.current.Value, p.current.Line))
	}
}

// NEW: Handle assignment statements
func (p *Parser) parseAssignmentStatement() ASTNode {
	// identifier = expression;
	name := p.current.Value
	p.expect(lexer.IDENTIFIER, "")

	// Check for assignment operators: =, +=, -=, *=, /=
	if p.current.Type != lexer.OPERATOR {
		panic(fmt.Sprintf("Expected assignment operator, got: %s '%s'",
			p.current.Type, p.current.Value))
	}

	op := p.current.Value
	p.next() // eat the operator

	value := p.parseExpression()
	p.expect(lexer.PUNCTUATION, ";")

	return Assignment{Name: name, Op: op, Value: value}
}

func (p *Parser) parseVariableDeclaration() ASTNode {
	typeKeyword := p.current.Value
	p.expect(lexer.KEYWORD, "")

	name := p.current.Value
	p.expect(lexer.IDENTIFIER, "")

	p.expect(lexer.OPERATOR, "=")

	var value ASTNode
	if p.current.Type == lexer.NUMBER || p.current.Type == lexer.STRING {
		value = Literal{Value: p.current.Value}
		p.next()
	} else if p.current.Type == lexer.IDENTIFIER {
		value = Identifier{Name: p.current.Value}
		p.next()
	} else {
		panic("Expected number, string, or identifier in variable declaration")
	}

	p.expect(lexer.PUNCTUATION, ";")

	return VariableDecl{Type: typeKeyword, Name: name, Value: value}
}

func (p *Parser) parseWhileStatement() ASTNode {
	p.expect(lexer.KEYWORD, "while")
	p.expect(lexer.PUNCTUATION, "(")

	condition := p.parseExpression()

	p.expect(lexer.PUNCTUATION, ")")
	p.expect(lexer.PUNCTUATION, "{")

	body := make([]ASTNode, 0)
	for p.current.Value != "}" && p.current.Type != lexer.EOF {
		body = append(body, p.parseStatement())
	}

	p.expect(lexer.PUNCTUATION, "}")

	return WhileLoop{Condition: condition, Body: body}
}

func (p *Parser) parseIfStatement() ASTNode {
	p.expect(lexer.KEYWORD, "if")
	p.expect(lexer.PUNCTUATION, "(")

	condition := p.parseExpression()

	p.expect(lexer.PUNCTUATION, ")")
	p.expect(lexer.PUNCTUATION, "{")

	thenBranch := make([]ASTNode, 0)
	for p.current.Value != "}" && p.current.Type != lexer.EOF {
		thenBranch = append(thenBranch, p.parseStatement())
	}

	p.expect(lexer.PUNCTUATION, "}")

	var elseBranch []ASTNode
	if p.current.Value == "else" {
		p.expect(lexer.KEYWORD, "else")
		p.expect(lexer.PUNCTUATION, "{")

		elseBranch = make([]ASTNode, 0)
		for p.current.Value != "}" && p.current.Type != lexer.EOF {
			elseBranch = append(elseBranch, p.parseStatement())
		}

		p.expect(lexer.PUNCTUATION, "}")
	}

	return IfStatement{
		Condition:  condition,
		ThenBranch: thenBranch,
		ElseBranch: elseBranch,
	}
}

// IMPROVED expression parser
func (p *Parser) parseExpression() ASTNode {
	return p.parseComparison()
}

func (p *Parser) parseComparison() ASTNode {
	left := p.parseAdditive()

	if p.current.Type == lexer.OPERATOR {
		switch p.current.Value {
		case "!=", "==", "<", ">", "<=", ">=":
			op := p.current.Value
			p.next()
			right := p.parseAdditive()
			return BinaryOp{Left: left, Op: op, Right: right}
		}
	}

	return left
}

func (p *Parser) parseAdditive() ASTNode {
	left := p.parsePrimary()

	// Handle +, - operators
	for p.current.Type == lexer.OPERATOR && (p.current.Value == "+" || p.current.Value == "-") {
		op := p.current.Value
		p.next()
		right := p.parsePrimary()
		left = BinaryOp{Left: left, Op: op, Right: right}
	}

	return left
}

func (p *Parser) parsePrimary() ASTNode {
	switch p.current.Type {
	case lexer.IDENTIFIER:
		ident := Identifier{Name: p.current.Value}
		p.next()
		return ident

	case lexer.NUMBER, lexer.STRING:
		literal := Literal{Value: p.current.Value}
		p.next()
		return literal

	case lexer.PUNCTUATION:
		if p.current.Value == "(" {
			p.next() // eat '('
			expr := p.parseExpression()
			p.expect(lexer.PUNCTUATION, ")")
			return expr
		}
		fallthrough

	default:
		panic(fmt.Sprintf("Unexpected token in expression: %s '%s'",
			p.current.Type, p.current.Value))
	}
}
