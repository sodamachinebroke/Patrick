package parser

import (
	"fmt"
	"strings"
)

// AST Node interface
type ASTNode interface {
	String() string
}

type Program struct {
	Statements []ASTNode
}

func (p Program) String() string {
	var stmts []string
	for _, stmt := range p.Statements {
		stmts = append(stmts, stmt.String())
	}
	return fmt.Sprintf("Program(%s)", strings.Join(stmts, ", "))
}

type VariableDecl struct {
	Type  string
	Name  string
	Value ASTNode
}

func (v VariableDecl) String() string {
	return fmt.Sprintf("VarDecl(%s %s = %v)", v.Type, v.Name, v.Value)
}

// NEW: Assignment node for statements like x = 5;
type Assignment struct {
	Name  string
	Op    string // "=" or "+=" etc.
	Value ASTNode
}

func (a Assignment) String() string {
	return fmt.Sprintf("Assignment(%s %s %v)", a.Name, a.Op, a.Value)
}

type WhileLoop struct {
	Condition ASTNode
	Body      []ASTNode
}

func (w WhileLoop) String() string {
	var bodyStmts []string
	for _, stmt := range w.Body {
		bodyStmts = append(bodyStmts, stmt.String())
	}
	return fmt.Sprintf("While(%v) { %s }", w.Condition, strings.Join(bodyStmts, "; "))
}

type IfStatement struct {
	Condition  ASTNode
	ThenBranch []ASTNode
	ElseBranch []ASTNode
}

func (i IfStatement) String() string {
	var thenStmts []string
	for _, stmt := range i.ThenBranch {
		thenStmts = append(thenStmts, stmt.String())
	}
	var elseStmts []string
	for _, stmt := range i.ElseBranch {
		elseStmts = append(elseStmts, stmt.String())
	}
	return fmt.Sprintf("If(%v) { %s } Else { %s }", i.Condition,
		strings.Join(thenStmts, "; "), strings.Join(elseStmts, "; "))
}

// Expression nodes
type Literal struct {
	Value string
}

func (l Literal) String() string {
	return fmt.Sprintf("Literal(%s)", l.Value)
}

type BinaryOp struct {
	Left  ASTNode
	Op    string
	Right ASTNode
}

func (b BinaryOp) String() string {
	return fmt.Sprintf("BinaryOp(%v %s %v)", b.Left, b.Op, b.Right)
}

type Identifier struct {
	Name string
}

func (i Identifier) String() string {
	return fmt.Sprintf("Identifier(%s)", i.Name)
}
