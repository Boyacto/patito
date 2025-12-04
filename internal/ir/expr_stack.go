// internal/ir/expr_stack.go
package ir

import "patito/internal/core"

type ExprContext struct {
	Cube    interface{} // SemanticCube
	Alloc   interface{} // AddressAllocator
	Emitter *QuadEmitter
	Stack   []core.VirtualAddress
}

func NewExprContext(cube, alloc interface{}, emitter *QuadEmitter) *ExprContext {
	return &ExprContext{
		Cube:    cube,
		Alloc:   alloc,
		Emitter: emitter,
		Stack:   make([]core.VirtualAddress, 0),
	}
}

func (ec *ExprContext) Push(addr core.VirtualAddress) {
	ec.Stack = append(ec.Stack, addr)
}

func (ec *ExprContext) Pop() core.VirtualAddress {
	if len(ec.Stack) == 0 {
		return 0
	}
	top := ec.Stack[len(ec.Stack)-1]
	ec.Stack = ec.Stack[:len(ec.Stack)-1]
	return top
}

type ControlFlowContext struct {
	JumpStack []int
}

// Push adds a quad index to the jump stack
func (cfc *ControlFlowContext) Push(quadIdx int) {
	cfc.JumpStack = append(cfc.JumpStack, quadIdx)
}

// Pop removes and returns the top quad index
func (cfc *ControlFlowContext) Pop() int {
	if len(cfc.JumpStack) == 0 {
		panic("empty jump stack")
	}
	idx := cfc.JumpStack[len(cfc.JumpStack)-1]
	cfc.JumpStack = cfc.JumpStack[:len(cfc.JumpStack)-1]
	return idx
}

// Top returns the top quad index without removing it
func (cfc *ControlFlowContext) Top() int {
	if len(cfc.JumpStack) == 0 {
		panic("empty jump stack")
	}
	return cfc.JumpStack[len(cfc.JumpStack)-1]
}
