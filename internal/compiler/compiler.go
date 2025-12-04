// internal/compiler/compiler.go
package compiler

import (
	"io"

	"patito/internal/frontend"
	"patito/internal/obj"
	"patito/internal/semantics"

	"github.com/antlr4-go/antlr/v4"
)

func Compile(r io.Reader) (*obj.Program, error) {
	parseResult, err := frontend.Parse(r)
	if err != nil {
		return nil, err
	}

	listener := semantics.NewCompilerListener()
	antlr.ParseTreeWalkerDefault.Walk(listener, parseResult.Tree)

	prog := &obj.Program{
		Quads:      listener.Emitter.Quads,
		DirFunc:    listener.DirFunc,
		ConstTable: listener.ConstTable,
	}
	return prog, nil
}
