package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	input := flag.String("expr", "1+2", "expression to evaluate")
	help := flag.Bool("help", false, "show help")
	flag.Parse()

	if help != nil && *help {
		fmt.Printf("Usage of %v:\n", os.Args[0])
		flag.PrintDefaults()

		os.Exit(0)
	}

	fmt.Println("input:", *input)

	tokens := Tokenize(*input)
	fmt.Println("tokens:", tokens)

	nodes := Pratt(tokens)
	fmt.Println("nodes:", nodes)

	result := nodes.Eval()
	fmt.Println("result:", result)
}
