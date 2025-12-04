package ir

import (
	"fmt"
	"strings"

	"patito/internal/core"
)

type Quad struct {
	Op   OpCode
	Arg1 core.VirtualAddress
	Arg2 core.VirtualAddress
	Res  core.VirtualAddress
}

type QuadEmitter struct {
	Quads []Quad
}

func NewQuadEmitter() *QuadEmitter {
	return &QuadEmitter{Quads: make([]Quad, 0)}
}

func (e *QuadEmitter) Emit(op OpCode, a1, a2, res core.VirtualAddress) int {
	q := Quad{Op: op, Arg1: a1, Arg2: a2, Res: res}
	e.Quads = append(e.Quads, q)
	return len(e.Quads) - 1 // index (cont-1 처럼)
}

// String returns a string representation of a single Quad
func (q Quad) String() string {
	return fmt.Sprintf("%-10s %6d, %6d, %6d", q.Op.String(), q.Arg1, q.Arg2, q.Res)
}

// PrintQuads prints all quads in a formatted table
func (e *QuadEmitter) PrintQuads() string {
	var sb strings.Builder
	sb.WriteString("╔══════╦════════════╦════════╦════════╦════════╗\n")
	sb.WriteString("║ IDX  ║ OPERATION  ║  ARG1  ║  ARG2  ║  RES   ║\n")
	sb.WriteString("╠══════╬════════════╬════════╬════════╬════════╣\n")

	for i, q := range e.Quads {
		sb.WriteString(fmt.Sprintf("║ %4d ║ %-10s ║ %6d ║ %6d ║ %6d ║\n",
			i, q.Op.String(), q.Arg1, q.Arg2, q.Res))
	}

	sb.WriteString("╚══════╩════════════╩════════╩════════╩════════╝\n")
	return sb.String()
}

// PrintQuadsSimple prints quads in a simple format
func (e *QuadEmitter) PrintQuadsSimple() string {
	var sb strings.Builder
	for i, q := range e.Quads {
		sb.WriteString(fmt.Sprintf("%4d: %s\n", i, q.String()))
	}
	return sb.String()
}
