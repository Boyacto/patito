// internal/obj/program.go
package obj

import (
	"fmt"
	"strings"

	"patito/internal/ir"
	"patito/internal/semantics"
)

type Program struct {
	Quads      []ir.Quad
	DirFunc    *semantics.DirFunc
	ConstTable *semantics.ConstTable
}

// PrintQuads prints all quads in a formatted table
func (p *Program) PrintQuads() string {
	var sb strings.Builder
	sb.WriteString("╔══════╦════════════╦════════╦════════╦════════╗\n")
	sb.WriteString("║ IDX  ║ OPERATION  ║  ARG1  ║  ARG2  ║  RES   ║\n")
	sb.WriteString("╠══════╬════════════╬════════╬════════╬════════╣\n")

	for i, q := range p.Quads {
		sb.WriteString(fmt.Sprintf("║ %4d ║ %-10s ║ %6d ║ %6d ║ %6d ║\n",
			i, q.Op.String(), q.Arg1, q.Arg2, q.Res))
	}

	sb.WriteString("╚══════╩════════════╩════════╩════════╩════════╝\n")
	return sb.String()
}

// PrintQuadsSimple prints quads in a simple format
func (p *Program) PrintQuadsSimple() string {
	var sb strings.Builder
	for i, q := range p.Quads {
		sb.WriteString(fmt.Sprintf("%4d: %s\n", i, q.String()))
	}
	return sb.String()
}
