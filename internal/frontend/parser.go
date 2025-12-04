// internal/frontend/parser.go
package frontend

import (
	"fmt"
	"io"
	"strings"

	"patito/internal/frontend/gen"

	"github.com/antlr4-go/antlr/v4"
)

type ParseResult struct {
	Tree antlr.Tree
}

func Parse(reader io.Reader) (*ParseResult, error) {
	input := antlr.NewIoStream(reader)

	lexer := gen.NewPatitoLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := gen.NewPatitoParser(stream)

	// syntax error listener 부착
	parser.RemoveErrorListeners()
	errListener := NewErrorListener()
	parser.AddErrorListener(errListener)

	tree := parser.Program() // grammar: program rule이 시작심볼

	// 파싱 에러 확인
	if len(errListener.Errors) > 0 {
		return nil, fmt.Errorf("syntax errors:\n%s", strings.Join(errListener.Errors, "\n"))
	}

	return &ParseResult{Tree: tree}, nil
}
