// internal/ir/opcode.go
package ir

type OpCode int

const (
	OpAdd OpCode = iota
	OpSub
	OpMul
	OpDiv
	OpAssign

	// 관계 연산자 - 세분화
	OpEQ  // ==
	OpNE  // !=
	OpLT  // <
	OpGT  // >
	OpLE  // <=
	OpGE  // >=

	// 제어 흐름
	OpGoto
	OpGotoF
	OpGotoV // optional

	// 입출력
	OpPrint
	// OpRead // 나중에 필요하면

	// 함수 / 모듈
	OpERA
	OpParam
	OpGOSUB
	OpENDFunc

	// 기타 (return, etc)
	OpReturn
)

// String returns the string representation of an OpCode
func (op OpCode) String() string {
	switch op {
	case OpAdd:
		return "ADD"
	case OpSub:
		return "SUB"
	case OpMul:
		return "MUL"
	case OpDiv:
		return "DIV"
	case OpAssign:
		return "ASSIGN"
	case OpEQ:
		return "EQ"
	case OpNE:
		return "NE"
	case OpLT:
		return "LT"
	case OpGT:
		return "GT"
	case OpLE:
		return "LE"
	case OpGE:
		return "GE"
	case OpGoto:
		return "GOTO"
	case OpGotoF:
		return "GOTOF"
	case OpGotoV:
		return "GOTOV"
	case OpPrint:
		return "PRINT"
	case OpERA:
		return "ERA"
	case OpParam:
		return "PARAM"
	case OpGOSUB:
		return "GOSUB"
	case OpENDFunc:
		return "ENDFUNC"
	case OpReturn:
		return "RETURN"
	default:
		return "UNKNOWN"
	}
}
