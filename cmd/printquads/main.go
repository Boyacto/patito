// cmd/printquads/main.go
package main

import (
	"fmt"
	"os"

	"patito/internal/obj"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: printquads <file.pobj>")
		os.Exit(1)
	}

	filename := os.Args[1]

	// Load the program
	prog, err := obj.Load(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading file: %v\n", err)
		os.Exit(1)
	}

	// Print quads in table format
	fmt.Println("\n=== CUÁDRUPLOS (Table Format) ===")
	fmt.Print(prog.PrintQuads())

	// Print simple format (optional)
	if len(os.Args) > 2 && os.Args[2] == "-s" {
		fmt.Println("\n=== CUÁDRUPLOS (Simple Format) ===")
		fmt.Print(prog.PrintQuadsSimple())
	}

	// Print statistics
	fmt.Printf("\nTotal Quads: %d\n", len(prog.Quads))
}
