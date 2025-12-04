// cmd/patitoc/main.go
package main

import (
	"fmt"
	"os"

	"patito/internal/compiler"
	"patito/internal/obj"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("usage: patitoc <input.patito> <output.pobj>")
		os.Exit(1)
	}
	inPath := os.Args[1]
	outPath := os.Args[2]

	f, err := os.Open(inPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening file: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	prog, err := compiler.Compile(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "compilation error:\n%v\n", err)
		os.Exit(1)
	}

	if err := obj.Save(outPath, prog); err != nil {
		fmt.Fprintf(os.Stderr, "error saving output: %v\n", err)
		os.Exit(1)
	}
}
