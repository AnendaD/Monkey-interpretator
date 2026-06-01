package main

import (
	"interpretator/evaluator"
	"interpretator/lexer"
	"interpretator/object"
	"interpretator/parser"
	"strings"
	"syscall/js"
)

func evalMonkey(this js.Value, args []js.Value) interface{} {
	env := object.NewEnvironment()
	input := args[0].String()
	l := lexer.New(input)
	p := parser.New(l)

	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		return "Error " + strings.Join(p.Errors(), "\n")
	}

	evaluated := evaluator.Eval(program, env)

	return evaluated.Inspect()
}

func main() {
	c := make(chan struct{}, 0)

	js.Global().Set("evalMonkey", js.FuncOf(evalMonkey))

	<-c
}
