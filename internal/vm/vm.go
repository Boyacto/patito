// internal/vm/vm.go
package vm

import (
	"patito/internal/ir"
	"patito/internal/obj"
	"patito/internal/semantics"
)

type VM struct {
	Program        *obj.Program
	IP             int
	Globals        *Memory
	Consts         *Memory
	CallStack      *CallStack
	ReturnRegister Value // 리턴값 저장용 특수 레지스터
}

func NewVM(p *obj.Program) *VM {
	vm := &VM{
		Program:        p,
		IP:             0,
		Globals:        NewMemory(),
		Consts:         NewMemory(),
		CallStack:      NewCallStack(),
		ReturnRegister: Value{Kind: ValVoid}, // 초기값
	}

	// ConstTable → Const Memory 로드
	// Note: JSON unmarshals all numbers as float64
	for _, c := range p.ConstTable.All() {
		addr := Address(c.Addr)
		switch c.Type {
		case semantics.TypeInt:
			// JSON unmarshals numbers as float64
			if v, ok := c.Value.(float64); ok {
				vm.Consts.Set(addr, Int(int(v)))
			} else if v, ok := c.Value.(int); ok {
				vm.Consts.Set(addr, Int(v))
			}
		case semantics.TypeFloat:
			if v, ok := c.Value.(float64); ok {
				vm.Consts.Set(addr, Float(v))
			}
		case semantics.TypeBool:
			if v, ok := c.Value.(bool); ok {
				vm.Consts.Set(addr, Bool(v))
			}
		case semantics.TypeString:
			if v, ok := c.Value.(string); ok {
				vm.Consts.Set(addr, String(v))
			}
		}
	}

	// Global 변수는 기본값 0/false/"" 로 채우거나, 필요할 때 lazy init
	return vm
}

func (vm *VM) Run() {
	for vm.IP < len(vm.Program.Quads) {
		q := vm.Program.Quads[vm.IP]
		vm.IP++ // 기본적으로 다음 쿼드로

		switch q.Op {
		case ir.OpAssign:
			// res = arg1
			val := vm.read(q.Arg1)
			vm.write(q.Res, val)

		case ir.OpAdd:
			left := vm.read(q.Arg1)
			right := vm.read(q.Arg2)
			var result Value
			if left.Kind == ValInt && right.Kind == ValInt {
				result = Int(left.I + right.I)
			} else {
				result = Float(vm.toFloat(left) + vm.toFloat(right))
			}
			vm.write(q.Res, result)

		case ir.OpSub:
			left := vm.read(q.Arg1)
			right := vm.read(q.Arg2)
			var result Value
			if left.Kind == ValInt && right.Kind == ValInt {
				result = Int(left.I - right.I)
			} else {
				result = Float(vm.toFloat(left) - vm.toFloat(right))
			}
			vm.write(q.Res, result)

		case ir.OpMul:
			left := vm.read(q.Arg1)
			right := vm.read(q.Arg2)
			var result Value
			if left.Kind == ValInt && right.Kind == ValInt {
				result = Int(left.I * right.I)
			} else {
				result = Float(vm.toFloat(left) * vm.toFloat(right))
			}
			vm.write(q.Res, result)

		case ir.OpDiv:
			left := vm.read(q.Arg1)
			right := vm.read(q.Arg2)
			var result Value
			if left.Kind == ValInt && right.Kind == ValInt {
				result = Int(left.I / right.I)
			} else {
				result = Float(vm.toFloat(left) / vm.toFloat(right))
			}
			vm.write(q.Res, result)

		case ir.OpEQ:
			left := vm.read(q.Arg1)
			right := vm.read(q.Arg2)
			result := vm.equal(left, right)
			vm.write(q.Res, Bool(result))

		case ir.OpNE:
			left := vm.read(q.Arg1)
			right := vm.read(q.Arg2)
			result := !vm.equal(left, right)
			vm.write(q.Res, Bool(result))

		case ir.OpLT:
			left := vm.read(q.Arg1)
			right := vm.read(q.Arg2)
			result := vm.compare(left, right) < 0
			vm.write(q.Res, Bool(result))

		case ir.OpGT:
			left := vm.read(q.Arg1)
			right := vm.read(q.Arg2)
			result := vm.compare(left, right) > 0
			vm.write(q.Res, Bool(result))

		case ir.OpLE:
			left := vm.read(q.Arg1)
			right := vm.read(q.Arg2)
			result := vm.compare(left, right) <= 0
			vm.write(q.Res, Bool(result))

		case ir.OpGE:
			left := vm.read(q.Arg1)
			right := vm.read(q.Arg2)
			result := vm.compare(left, right) >= 0
			vm.write(q.Res, Bool(result))

		case ir.OpGoto:
			vm.IP = int(q.Res)

		case ir.OpGotoF:
			cond := vm.read(q.Arg1)
			if !cond.B {
				vm.IP = int(q.Res)
			}

		case ir.OpPrint:
			val := vm.read(q.Arg1)
			vm.printValue(val)

		case ir.OpERA:
			// size 정보는 주소 or 상수로 넘어오게 설계
			// 여기서는 단순 skeleton
			ar := ActivationRecord{Local: NewMemory()}
			vm.CallStack.Push(ar)

		case ir.OpParam:
			// Arg1: 인자 값 주소
			// Res: 파라미터의 실제 로컬 주소 (fn.ParamsAddrs[i]에서 가져옴)

			// OpParam must read argument from CALLER's context (not callee's)
			// Temporarily pop the new AR to access caller's memory
			ar := vm.CallStack.Pop()
			argVal := vm.read(q.Arg1) // Now reads from caller's context

			// Push the AR back and set the parameter
			vm.CallStack.Push(ar)
			paramAddr := Address(q.Res)
			ar.Local.Set(paramAddr, argVal)

		case ir.OpGOSUB:
			// 현재 IP 저장, 목적지로 점프
			top := vm.CallStack.Top()
			if top == nil {
				panic("OpGOSUB: no activation record")
			}
			top.IPRet = vm.IP
			vm.IP = int(q.Res)

		case ir.OpReturn:
			// Arg1: 리턴 값 주소 (0이면 void return)
			if q.Arg1 != 0 {
				vm.ReturnRegister = vm.read(q.Arg1)
			} else {
				vm.ReturnRegister = Value{Kind: ValVoid}
			}

			// Activation record pop
			if vm.CallStack.Depth() > 0 {
				ar := vm.CallStack.Pop()
				vm.IP = ar.IPRet
			} else {
				// 메인에서 return하면 프로그램 종료
				vm.IP = len(vm.Program.Quads)
			}

		case ir.OpENDFunc:
			// 함수 끝에 도달 (explicit return 없이)
			// void 함수의 경우 자동으로 return
			vm.ReturnRegister = Value{Kind: ValVoid}

			if vm.CallStack.Depth() > 0 {
				ar := vm.CallStack.Pop()
				vm.IP = ar.IPRet
			}

		default:
			// TODO: 나머지 opcode
		}
	}
}

// getSegment determines which memory segment an address belongs to
func (vm *VM) getSegment(addr semantics.VirtualAddress) string {
	a := int(addr)
	if a >= 1000 && a < 5000 {
		return "global"
	} else if a >= 5000 && a < 9000 {
		return "local"
	} else if a >= 9000 && a < 13000 {
		return "const"
	} else if a >= 13000 && a < 17000 {
		return "tempGlobal"
	} else if a >= 17000 && a < 21000 {
		return "tempLocal"
	}
	return "unknown"
}

// read reads from the appropriate memory segment based on address
func (vm *VM) read(addr semantics.VirtualAddress) Value {
	// 특수 주소: ReturnRegister
	if addr == 0xFFFF {
		return vm.ReturnRegister
	}

	a := Address(addr)
	seg := vm.getSegment(addr)

	switch seg {
	case "global", "tempGlobal":
		return vm.Globals.Get(a)
	case "const":
		return vm.Consts.Get(a)
	case "local", "tempLocal":
		// Try to get from current activation record, fallback to globals
		if vm.CallStack.Depth() > 0 {
			return vm.CallStack.Top().Local.Get(a)
		}
		return vm.Globals.Get(a)
	default:
		return vm.Globals.Get(a)
	}
}

// write writes to the appropriate memory segment based on address
func (vm *VM) write(addr semantics.VirtualAddress, v Value) {
	a := Address(addr)
	seg := vm.getSegment(addr)

	switch seg {
	case "global", "tempGlobal":
		vm.Globals.Set(a, v)
	case "local", "tempLocal":
		// Write to current activation record, fallback to globals
		if vm.CallStack.Depth() > 0 {
			vm.CallStack.Top().Local.Set(a, v)
		} else {
			vm.Globals.Set(a, v)
		}
	case "const":
		// Constants should not be written to, but just in case
		vm.Consts.Set(a, v)
	default:
		vm.Globals.Set(a, v)
	}
}

// toFloat converts a Value to float64 for arithmetic operations
func (vm *VM) toFloat(v Value) float64 {
	if v.Kind == ValInt {
		return float64(v.I)
	}
	return v.F
}

// printValue prints a value based on its type
func (vm *VM) printValue(v Value) {
	switch v.Kind {
	case ValInt:
		println(v.I)
	case ValFloat:
		println(v.F)
	case ValBool:
		println(v.B)
	case ValString:
		println(v.S)
	default:
		println("undefined")
	}
}

// compare compares two values and returns:
// -1 if left < right
//  0 if left == right
//  1 if left > right
func (vm *VM) compare(left, right Value) int {
	// 두 값 모두 int인 경우
	if left.Kind == ValInt && right.Kind == ValInt {
		if left.I < right.I {
			return -1
		}
		if left.I > right.I {
			return 1
		}
		return 0
	}

	// 하나라도 float인 경우 - float로 변환 후 비교
	leftF := vm.toFloat(left)
	rightF := vm.toFloat(right)

	if leftF < rightF {
		return -1
	}
	if leftF > rightF {
		return 1
	}
	return 0
}

// equal checks if two values are equal
func (vm *VM) equal(left, right Value) bool {
	return vm.compare(left, right) == 0
}
