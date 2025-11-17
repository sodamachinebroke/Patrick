package main

import (
	"fmt"
	"patrick/lexer"
	"patrick/parser"
	"patrick/utils"
)

func main() {
	sourceCode, err := utils.ReadFile("source.txt")
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return

	}

	fmt.Println("===SOURCE CODE===")
	fmt.Println(sourceCode)
	fmt.Println()

	fmt.Println("===LEXICAL ANALYSIS===")
	lexer := lexer.NewLexer(sourceCode)
	tokens := lexer.Tokenize()

	for _, token := range tokens {
		fmt.Println(token)
	}

	fmt.Println()

	fmt.Println("===SYNTAX ANALYSIS===")
	parser := parser.NewParser(tokens)

	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Parser error: %v\n", r)
		}
	}()

	ast := parser.Parse()

	fmt.Println("Syntax tree:")
	fmt.Println(ast.String())
}
