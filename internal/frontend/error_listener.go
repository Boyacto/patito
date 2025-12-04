// internal/frontend/error_listener.go
package frontend

import (
	"fmt"

	"github.com/antlr4-go/antlr/v4"
)

type ErrorListener struct {
	*antlr.DefaultErrorListener
	Errors []string
}

func NewErrorListener() *ErrorListener {
	return &ErrorListener{
		Errors: make([]string, 0),
	}
}

func (e *ErrorListener) SyntaxError(recognizer antlr.Recognizer, offendingSymbol interface{}, line, column int, msg string, ex antlr.RecognitionException) {
	errMsg := fmt.Sprintf("line %d:%d %s", line, column, msg)
	e.Errors = append(e.Errors, errMsg)
}
