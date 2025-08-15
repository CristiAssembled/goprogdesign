package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// 🧱 Token
type Token struct {
	Type  string
	Value string
}

// 🌳 AST Node
type Node struct {
	Type     string
	Value    string
	Children []*Node
}

// 🗃️ Environment
type Env struct {
	Vars map[string]int
}

func NewEnv() *Env {
	return &Env{Vars: make(map[string]int)}
}

// 🗺️ SyntaxMap: Holds custom keywords and operators
type SyntaxMap struct {
	Keywords  map[string]string
	Operators map[string]string
}

// 🔧 Default syntax
var syntax SyntaxMap = SyntaxMap{
	Keywords: map[string]string{
		"let":   "LET",
		"print": "PRINT",
	},
	Operators: map[string]string{
		"+": "PLUS",
		"-": "MINUS",
		"*": "MULT",
		"/": "DIV",
		"=": "ASSIGN",
	},
}

// 🧩 SetSyntax: Customize keywords and operators in one line
func SetSyntax(custom SyntaxMap) {
	for k, v := range custom.Keywords {
		syntax.Keywords[k] = v
	}
	for k, v := range custom.Operators {
		syntax.Operators[k] = v
	}
}

// 🧠 Lexer
func Lex(source string) []Token {
	parts := strings.Fields(source)
	tokens := []Token{}
	for _, part := range parts {
		if typ, ok := syntax.Keywords[part]; ok {
			tokens = append(tokens, Token{Type: typ, Value: part})
		} else if typ, ok := syntax.Operators[part]; ok {
			tokens = append(tokens, Token{Type: typ, Value: part})
		} else if isNumber(part) {
			tokens = append(tokens, Token{Type: "NUMBER", Value: part})
		} else {
			tokens = append(tokens, Token{Type: "IDENT", Value: part})
		}
	}
	return tokens
}

func isNumber(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

// 🌳 Parser
func Parse(tokens []Token) *Node {
	if len(tokens) == 0 {
		return &Node{Type: "Empty"}
	}

	if tokens[0].Type == "LET" && len(tokens) == 4 && tokens[2].Type == "ASSIGN" {
		return &Node{
			Type:  "LetStmt",
			Value: tokens[1].Value,
			Children: []*Node{
				{Type: "Number", Value: tokens[3].Value},
			},
		}
	}

	if tokens[0].Type == "PRINT" && len(tokens) == 2 {
		return &Node{
			Type:  "PrintStmt",
			Value: tokens[1].Value,
		}
	}

	if len(tokens) == 3 && tokens[0].Type == "IDENT" && tokens[1].Type == "ASSIGN" {
		return &Node{
			Type:  "AssignStmt",
			Value: tokens[0].Value,
			Children: []*Node{
				{Type: "Number", Value: tokens[2].Value},
			},
		}
	}

	if len(tokens) == 3 && tokens[0].Type == "NUMBER" && tokens[2].Type == "NUMBER" {
		return &Node{
			Type:  "BinaryExpr",
			Value: tokens[1].Value,
			Children: []*Node{
				{Type: "Number", Value: tokens[0].Value},
				{Type: "Number", Value: tokens[2].Value},
			},
		}
	}

	return &Node{Type: "Unknown"}
}

// 🧮 Evaluator
func Eval(node *Node, env *Env) int {
	switch node.Type {
	case "BinaryExpr":
		left := toInt(node.Children[0].Value)
		right := toInt(node.Children[1].Value)
		switch node.Value {
		case "+", "PLUS":
			return left + right
		case "-", "MINUS":
			return left - right
		case "*", "MULT":
			return left * right
		case "/", "DIV":
			return left / right
		}
	case "LetStmt":
		val := toInt(node.Children[0].Value)
		env.Vars[node.Value] = val
	case "AssignStmt":
		val := toInt(node.Children[0].Value)
		env.Vars[node.Value] = val
	case "PrintStmt":
		if val, ok := env.Vars[node.Value]; ok {
			fmt.Println(val)
		} else {
			fmt.Println("undefined:", node.Value)
		}
	}
	return 0
}

func toInt(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// 🧾 RunLang: One-liner runner
func RunLang(source string, env *Env) {
	tokens := Lex(source)
	ast := Parse(tokens)
	Eval(ast, env)
}

// 🧪 Debug
func Debug(source string) {
	tokens := Lex(source)
	fmt.Println("🔍 Tokens:")
	for _, t := range tokens {
		fmt.Println(" ", t)
	}
	ast := Parse(tokens)
	fmt.Println("🌳 AST:")
	fmt.Println(" ", ast)
}

// 🗣️ REPL
func REPL() {
	env := NewEnv()
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("🧠 goprogdesign REPL. Type 'exit' to quit.")
	for {
		fmt.Print(">> ")
		scanner.Scan()
		line := scanner.Text()
		if line == "exit" {
			break
		}
		RunLang(line, env)
	}
}
