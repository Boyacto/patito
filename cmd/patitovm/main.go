// cmd/patitovm/main.go
package main

import (
	"fmt"
	"os"

	"patito/internal/obj"
	"patito/internal/vm"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: patitovm <program.pobj>")
		os.Exit(1)
	}

	prog, err := obj.Load(os.Args[1])
	if err != nil {
		panic(err)
	}

	v := vm.NewVM(prog)
	v.Run()
}
