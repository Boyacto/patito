// internal/semantics/listener.go
package semantics

import (
	"fmt"
	"strconv"

	"patito/internal/frontend/gen"
	"patito/internal/ir"
)

type CompilerListener struct {
	gen.BasePatitoListener

	DirFunc        *DirFunc
	CurrentFunc    *FunctionEntry
	GlobalVarTable *VarTable

	ConstTable *ConstTable
	AddrAlloc  *AddressAllocator

	ExprCtx   *ir.ExprContext
	CtrlCtx   *ir.ControlFlowContext
	Emitter   *ir.QuadEmitter
	MainQuad0 int // GOTO main patch 용
	MainStart int // main body 시작 quad index

	TypeStack []TypeTag // 표현식 타입 추적
}

func NewCompilerListener() *CompilerListener {
	dir := NewDirFunc()
	globalVars := NewVarTable()
	addr := NewAddressAllocator()
	emitter := ir.NewQuadEmitter()
	cube := NewSemanticCube()

	exprCtx := ir.NewExprContext(cube, addr, emitter)
	ctrlCtx := &ir.ControlFlowContext{}

	return &CompilerListener{
		DirFunc:        dir,
		GlobalVarTable: globalVars,
		ConstTable:     NewConstTable(),
		AddrAlloc:      addr,
		ExprCtx:        exprCtx,
		CtrlCtx:        ctrlCtx,
		Emitter:        emitter,
		TypeStack:      make([]TypeTag, 0),
	}
}

func (l *CompilerListener) EnterProgram(ctx *gen.ProgramContext) {
	// program ID ; varsOpt funcsOpt main body end EOF
	// 1) DirFunc에 program (global scope) 추가
	progName := ctx.ID().GetText()
	fn, _ := l.DirFunc.AddFunction(progName, TypeVoid)
	fn.VarTable = l.GlobalVarTable

	// 2) GOTO main 쿼드 자리 예약
	mainGotoIdx := l.Emitter.Emit(ir.OpGoto, 0, 0, 0) // destination은 나중에 패치
	l.MainQuad0 = mainGotoIdx
}

func (l *CompilerListener) ExitProgram(ctx *gen.ProgramContext) {
	// ⚠️ Validation: MainStart가 0이면 경고
	if l.MainStart == 0 {
		panic(fmt.Sprintf("FATAL: MainStart is 0! EnterFuncBody was not called for main body.\n"+
			"This will cause infinite loop (GOTO 0 -> Quad[0] -> GOTO 0).\n"+
			"Check if:\n"+
			"1. Grammar is correct (program uses funcBody)\n"+
			"2. ANTLR parser is regenerated\n"+
			"3. Listener is properly registered\n"+
			"4. Test file has no syntax errors"))
	}

	// GOTO main 패치 (MainStart는 EnterFuncBody에서 설정됨)
	l.Emitter.Quads[l.MainQuad0].Res = VirtualAddress(l.MainStart)
}

// EnterFuncBody - 함수/main body 시작 처리
func (l *CompilerListener) EnterFuncBody(ctx *gen.FuncBodyContext) {
	parent := ctx.GetParent()

	switch parent.(type) {
	case *gen.ProgramContext:
		// main 시작점 설정
		l.MainStart = len(l.Emitter.Quads)

	case *gen.FuncDeclContext:
		// 일반 함수 body 시작점 설정
		if l.CurrentFunc != nil {
			l.CurrentFunc.QuadStart = len(l.Emitter.Quads)
		}
	}
}

// EnterBody는 statement 내부의 중첩 블록용으로만 사용
func (l *CompilerListener) EnterBody(ctx *gen.BodyContext) {
	// 중첩 블록 처리 (현재는 특별한 작업 없음)
}

// 변수 선언 묶음: VARS varGroup+ 의 varGroup
func (l *CompilerListener) ExitVarGroup(ctx *gen.VarGroupContext) {
	// idList : ID (COMMA ID)*
	// typeSpec : INT_KW | FLOAT_KW
	if ctx.TypeSpec() == nil {
		// Debug: print the context text
		panic(fmt.Sprintf("TypeSpec is nil in VarGroup, context text: '%s'", ctx.GetText()))
	}
	tokType := ctx.TypeSpec().GetText()
	varType := TypeInt
	if tokType == "float" {
		varType = TypeFloat
	}

	ids := ctx.IdList().AllID()
	for _, idTok := range ids {
		name := idTok.GetText()
		// global vs local 구분
		var addr VirtualAddress
		if l.CurrentFunc == nil || l.CurrentFunc.Name == "program" {
			addr = l.AddrAlloc.NewGlobal(varType)
			if err := l.GlobalVarTable.AddVar(name, varType, addr); err != nil {
				panic(err)
			}
		} else {
			addr = l.AddrAlloc.NewLocal(varType)
			if err := l.CurrentFunc.VarTable.AddVar(name, varType, addr); err != nil {
				panic(err)
			}
		}
	}
}

// 함수 선언
func (l *CompilerListener) EnterFuncDecl(ctx *gen.FuncDeclContext) {
	// (VOID | typeSpec) ID '(' paramListOpt ')' '{' varsOpt body '}' ';'
	name := ctx.ID().GetText()
	var retType TypeTag = TypeVoid
	if ctx.TypeSpec() != nil {
		if ctx.TypeSpec().INT_KW() != nil {
			retType = TypeInt
		} else {
			retType = TypeFloat
		}
	}
	fn, err := l.DirFunc.AddFunction(name, retType)
	if err != nil {
		panic(err)
	}
	l.CurrentFunc = fn
	l.CurrentFunc.VarTable = NewVarTable()
	// QuadStart는 EnterFuncBody에서 설정됨

	// 파라미터 처리
	paramListOpt := ctx.ParamListOpt()
	if paramListOpt != nil && paramListOpt.ParamList() != nil {
		params := paramListOpt.ParamList().AllParam()
		for _, paramCtx := range params {
			// 파라미터 이름과 타입 추출
			paramName := paramCtx.ID().GetText()
			paramTypeStr := paramCtx.TypeSpec().GetText()

			var paramType TypeTag
			if paramTypeStr == "int" {
				paramType = TypeInt
			} else {
				paramType = TypeFloat
			}

			// 로컬 주소 할당 (파라미터가 먼저 등록됨)
			addr := l.AddrAlloc.NewLocal(paramType)

			// FunctionEntry에 타입과 주소 모두 저장
			l.CurrentFunc.Params = append(l.CurrentFunc.Params, paramType)
			l.CurrentFunc.ParamsAddrs = append(l.CurrentFunc.ParamsAddrs, addr)

			// 로컬 변수로 등록 (함수 내부에서 접근 가능)
			if err := l.CurrentFunc.VarTable.AddVar(paramName, paramType, addr); err != nil {
				panic(err)
			}
		}
	}
}

func (l *CompilerListener) ExitFuncDecl(ctx *gen.FuncDeclContext) {
	// 함수 끝나면 ENDFunc 쿼드 추가
	l.Emitter.Emit(ir.OpENDFunc, 0, 0, 0)
	// TODO: local/temporal 개수 DirFunc에 집계
	l.CurrentFunc = nil
}

// ExitReturnStmt - RETURN 문 처리
func (l *CompilerListener) ExitReturnStmt(ctx *gen.ReturnStmtContext) {
	if ctx.Expr() != nil {
		// 리턴 표현식이 있는 경우
		retType := l.TypeStack[len(l.TypeStack)-1]
		l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
		retAddr := l.ExprCtx.Pop()

		// 타입 체크
		if l.CurrentFunc == nil {
			panic("return statement outside function")
		}
		if l.CurrentFunc.Return != retType {
			panic(fmt.Errorf("return type mismatch: expected %v, got %v",
				TypeTagToString(l.CurrentFunc.Return),
				TypeTagToString(retType)))
		}

		// OpReturn 생성 (Arg1에 리턴 값 주소)
		l.Emitter.Emit(ir.OpReturn, retAddr, 0, 0)
	} else {
		// 리턴 표현식이 없는 경우 (void return)
		if l.CurrentFunc != nil && l.CurrentFunc.Return != TypeVoid {
			panic(fmt.Errorf("void return in non-void function"))
		}
		l.Emitter.Emit(ir.OpReturn, 0, 0, 0)
	}
}

// ExitFcall - 함수 호출 처리
func (l *CompilerListener) ExitFcall(ctx *gen.FcallContext) {
	funcName := ctx.ID().GetText()

	// 함수 조회
	fn, ok := l.DirFunc.Get(funcName)
	if !ok {
		panic(fmt.Errorf("undefined function: %s", funcName))
	}

	// 인자 개수 확인
	var argCount int
	if ctx.ArgListOpt() != nil && ctx.ArgListOpt().ArgList() != nil {
		argCount = len(ctx.ArgListOpt().ArgList().AllExpr())
	}

	if argCount != len(fn.Params) {
		panic(fmt.Errorf("function %s expects %d arguments, got %d",
			funcName, len(fn.Params), argCount))
	}

	// ERA (Activation Record 생성)
	l.Emitter.Emit(ir.OpERA, 0, 0, 0)

	// 인자들을 역순으로 pop하여 OpParam 생성
	// Stack에는 마지막 인자가 top에 있으므로 역순으로 처리
	for i := argCount - 1; i >= 0; i-- {
		argType := l.TypeStack[len(l.TypeStack)-1]
		l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
		argAddr := l.ExprCtx.Pop()

		// 타입 체크
		expectedType := fn.Params[i]
		if argType != expectedType {
			panic(fmt.Errorf("argument %d type mismatch: expected %v, got %v",
				i, TypeTagToString(expectedType), TypeTagToString(argType)))
		}

		// OpParam 생성 (Arg1에 인자 값 주소, Res에 파라미터 실제 주소)
		l.Emitter.Emit(ir.OpParam, argAddr, 0, fn.ParamsAddrs[i])
	}

	// GOSUB (함수 호출)
	l.Emitter.Emit(ir.OpGOSUB, 0, 0, VirtualAddress(fn.QuadStart))

	// 리턴값 처리
	if fn.Return != TypeVoid {
		// 리턴값이 있는 경우, 특수 주소 0xFFFF에서 읽어서 temp에 저장
		tempAddr := l.newTemp(fn.Return)
		// OpAssign: 0xFFFF (return register) -> tempAddr
		l.Emitter.Emit(ir.OpAssign, VirtualAddress(0xFFFF), 0, tempAddr)

		// 표현식 스택에 push (fcall이 expr 안에서 사용될 수 있음)
		l.ExprCtx.Push(tempAddr)
		l.TypeStack = append(l.TypeStack, fn.Return)
	}
}

// 리터럴 처리
func (l *CompilerListener) ExitLiteral(ctx *gen.LiteralContext) {
	var addr VirtualAddress
	var typ TypeTag

	if ctx.INT_LIT() != nil {
		// int 리터럴
		val, _ := strconv.Atoi(ctx.INT_LIT().GetText())
		existingAddr, ok := l.ConstTable.Get(val)
		if !ok {
			addr = l.AddrAlloc.NewConst(TypeInt)
			l.ConstTable.Add(val, TypeInt, addr)
		} else {
			addr = existingAddr
		}
		typ = TypeInt
		l.ExprCtx.Push(addr)
		l.TypeStack = append(l.TypeStack, typ)

	} else if ctx.FLOAT_LIT() != nil {
		// float 리터럴
		val, _ := strconv.ParseFloat(ctx.FLOAT_LIT().GetText(), 64)
		existingAddr, ok := l.ConstTable.Get(val)
		if !ok {
			addr = l.AddrAlloc.NewConst(TypeFloat)
			l.ConstTable.Add(val, TypeFloat, addr)
		} else {
			addr = existingAddr
		}
		typ = TypeFloat
		l.ExprCtx.Push(addr)
		l.TypeStack = append(l.TypeStack, typ)

	} else if ctx.STRING_LIT() != nil {
		// string 리터럴
		val := ctx.STRING_LIT().GetText()
		val = val[1 : len(val)-1] // 따옴표 제거
		existingAddr, ok := l.ConstTable.Get(val)
		if !ok {
			addr = l.AddrAlloc.NewConst(TypeString)
			l.ConstTable.Add(val, TypeString, addr)
		} else {
			addr = existingAddr
		}
		typ = TypeString
		l.ExprCtx.Push(addr)
		l.TypeStack = append(l.TypeStack, typ)
	}
}

// 표현식 처리
func (l *CompilerListener) ExitExpr(ctx *gen.ExprContext) {
	// 1) 변수 ID 케이스 (sign? ID, fcall 제외)
	if ctx.ID() != nil && ctx.Fcall() == nil {
		name := ctx.ID().GetText()
		ve := l.lookupVar(name)

		// sign 처리
		if ctx.Sign() != nil {
			signOp := ctx.Sign().GetText()
			if signOp == "-" {
				// unary minus: temp = 0 - var
				zeroAddr, ok := l.ConstTable.Get(0)
				if !ok {
					zeroAddr = l.AddrAlloc.NewConst(ve.Type)
					if ve.Type == TypeInt {
						l.ConstTable.Add(0, TypeInt, zeroAddr)
					} else {
						l.ConstTable.Add(0.0, TypeFloat, zeroAddr)
					}
				}

				tempAddr := l.newTemp(ve.Type)
				l.Emitter.Emit(ir.OpSub, zeroAddr, ve.Addr, tempAddr)
				l.ExprCtx.Push(tempAddr)
				l.TypeStack = append(l.TypeStack, ve.Type)
				return
			}
		}

		l.ExprCtx.Push(ve.Addr)
		l.TypeStack = append(l.TypeStack, ve.Type)
		return
	}

	// 2) 리터럴 케이스 (sign? literal) - 리터럴은 ExitLiteral에서 처리됨
	if ctx.Literal() != nil {
		// sign 처리
		if ctx.Sign() != nil {
			signOp := ctx.Sign().GetText()
			if signOp == "-" {
				// 이미 스택에 리터럴이 push됨, unary minus 적용
				litType := l.TypeStack[len(l.TypeStack)-1]
				l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
				litAddr := l.ExprCtx.Pop()

				zeroAddr, ok := l.ConstTable.Get(0)
				if !ok {
					zeroAddr = l.AddrAlloc.NewConst(litType)
					if litType == TypeInt {
						l.ConstTable.Add(0, TypeInt, zeroAddr)
					} else {
						l.ConstTable.Add(0.0, TypeFloat, zeroAddr)
					}
				}

				tempAddr := l.newTemp(litType)
				l.Emitter.Emit(ir.OpSub, zeroAddr, litAddr, tempAddr)
				l.ExprCtx.Push(tempAddr)
				l.TypeStack = append(l.TypeStack, litType)
			}
		}
		return
	}

	// 3) 이항 연산: expr op expr
	if len(ctx.AllExpr()) == 2 {
		// 오퍼랜드와 타입 pop
		rightType := l.TypeStack[len(l.TypeStack)-1]
		l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
		rightAddr := l.ExprCtx.Pop()

		leftType := l.TypeStack[len(l.TypeStack)-1]
		l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
		leftAddr := l.ExprCtx.Pop()

		// 연산자 추출
		var op string
		if ctx.PLUS() != nil {
			op = "+"
		} else if ctx.MINUS() != nil {
			op = "-"
		} else if ctx.MULT() != nil {
			op = "*"
		} else if ctx.DIV() != nil {
			op = "/"
		} else if ctx.RELOP() != nil {
			op = ctx.RELOP().GetText()
		}

		// SemanticCube로 타입 체크
		cube := l.ExprCtx.Cube.(SemanticCube)
		resultType, err := cube.Lookup(leftType, rightType, op)
		if err != nil {
			panic(err)
		}

		// temp 변수 할당 및 quad 생성
		tempAddr := l.newTemp(resultType)

		var opCode ir.OpCode
		switch op {
		case "+":
			opCode = ir.OpAdd
		case "-":
			opCode = ir.OpSub
		case "*":
			opCode = ir.OpMul
		case "/":
			opCode = ir.OpDiv
		case "==":
			opCode = ir.OpEQ
		case "!=":
			opCode = ir.OpNE
		case "<":
			opCode = ir.OpLT
		case ">":
			opCode = ir.OpGT
		case "<=":
			opCode = ir.OpLE
		case ">=":
			opCode = ir.OpGE
		}

		l.Emitter.Emit(opCode, leftAddr, rightAddr, tempAddr)
		l.ExprCtx.Push(tempAddr)
		l.TypeStack = append(l.TypeStack, resultType)
		return
	}

	// 4) 괄호: (expr) - pass-through, 이미 처리됨
	// 5) fcall - 3단계에서 구현
}

// 할당문 처리
func (l *CompilerListener) ExitAssign(ctx *gen.AssignContext) {
	// assign: ID ASSIGN expr SEMI
	name := ctx.ID().GetText()
	ve := l.lookupVar(name)

	// expr 결과 pop
	exprType := l.TypeStack[len(l.TypeStack)-1]
	l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
	exprAddr := l.ExprCtx.Pop()

	// 타입 체크
	if ve.Type != exprType {
		panic(fmt.Errorf("type mismatch in assignment: %s is %v, expr is %v",
			name, TypeTagToString(ve.Type), TypeTagToString(exprType)))
	}

	// Assign Quad 생성
	l.Emitter.Emit(ir.OpAssign, exprAddr, 0, ve.Addr)
}

// Print 처리
func (l *CompilerListener) ExitPrintStmt(ctx *gen.PrintStmtContext) {
	// PRINT LPAREN printArgs RPAREN SEMI
	// printArgs: expr (COMMA expr)*
	argCount := len(ctx.PrintArgs().AllExpr())

	// 역순으로 pop하여 정순으로 저장
	addrs := make([]VirtualAddress, argCount)
	for i := argCount - 1; i >= 0; i-- {
		l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
		addrs[i] = l.ExprCtx.Pop()
	}

	// 각 인자에 대해 Print quad 생성
	for i := 0; i < argCount; i++ {
		l.Emitter.Emit(ir.OpPrint, addrs[i], 0, 0)
	}
}

// 헬퍼 함수: 변수 조회 (local -> global 순서)
func (l *CompilerListener) lookupVar(name string) VarEntry {
	var ve VarEntry
	var ok bool

	// local 우선
	if l.CurrentFunc != nil && l.CurrentFunc.VarTable != nil {
		ve, ok = l.CurrentFunc.VarTable.Get(name)
	}
	// global
	if !ok {
		ve, ok = l.GlobalVarTable.Get(name)
	}
	if !ok {
		panic(fmt.Errorf("undefined variable: %s", name))
	}
	return ve
}

// 헬퍼 함수: 임시 변수 생성
func (l *CompilerListener) newTemp(t TypeTag) VirtualAddress {
	if l.CurrentFunc == nil || l.CurrentFunc.Name == "program" {
		return l.AddrAlloc.NewTempGlobal(t)
	}
	return l.AddrAlloc.NewTempLocal(t)
}

// EnterIfBlock - IF 조건식이 평가된 직후 호출됨
func (l *CompilerListener) EnterIfBlock(ctx *gen.IfBlockContext) {
	// 조건식 결과 pop (TypeBool 보장됨)
	condAddr := l.ExprCtx.Pop()
	condType := l.TypeStack[len(l.TypeStack)-1]
	l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]

	// 타입 체크
	if condType != TypeBool {
		panic(fmt.Errorf("condition must be boolean, got %v", TypeTagToString(condType)))
	}

	// GotoF 생성 (조건이 false면 점프, 목적지는 나중에 패치)
	gotoFIdx := l.Emitter.Emit(ir.OpGotoF, condAddr, 0, 0)
	l.CtrlCtx.Push(gotoFIdx)
}

// ExitIfBlock - IF 블록 끝에서 호출됨
func (l *CompilerListener) ExitIfBlock(ctx *gen.IfBlockContext) {
	parent := ctx.GetParent().(*gen.ConditionContext)

	if parent.ELSE() != nil {
		// ELSE가 있는 경우: IF 블록 끝에 무조건 점프 생성 (ELSE 건너뛰기용)
		gotoIdx := l.Emitter.Emit(ir.OpGoto, 0, 0, 0)

		// GotoF 패치 (ELSE 시작 지점으로)
		gotoFIdx := l.CtrlCtx.Pop()
		l.Emitter.Quads[gotoFIdx].Res = VirtualAddress(len(l.Emitter.Quads))

		// Goto 인덱스를 스택에 푸시 (ELSE 끝에서 패치용)
		l.CtrlCtx.Push(gotoIdx)
	} else {
		// ELSE가 없는 경우: GotoF만 패치 (IF 끝으로)
		gotoFIdx := l.CtrlCtx.Pop()
		l.Emitter.Quads[gotoFIdx].Res = VirtualAddress(len(l.Emitter.Quads))
	}
}

// ExitElseBlock - ELSE 블록 끝에서 호출됨
func (l *CompilerListener) ExitElseBlock(ctx *gen.ElseBlockContext) {
	// IF 블록 끝의 Goto를 패치 (ELSE 이후로)
	gotoIdx := l.CtrlCtx.Pop()
	l.Emitter.Quads[gotoIdx].Res = VirtualAddress(len(l.Emitter.Quads))
}

// EnterCycle - WHILE 루프 시작 (조건식 평가 전)
func (l *CompilerListener) EnterCycle(ctx *gen.CycleContext) {
	// 루프 시작 지점 저장 (조건식이 평가되는 쿼드 위치)
	loopStart := len(l.Emitter.Quads)
	l.CtrlCtx.Push(loopStart)
}

// EnterWhileBlock - 조건식 평가 후, 루프 본문 진입 전
func (l *CompilerListener) EnterWhileBlock(ctx *gen.WhileBlockContext) {
	// 조건식 결과 pop
	condAddr := l.ExprCtx.Pop()
	condType := l.TypeStack[len(l.TypeStack)-1]
	l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]

	// 타입 체크
	if condType != TypeBool {
		panic(fmt.Errorf("while condition must be boolean, got %v", TypeTagToString(condType)))
	}

	// GotoF 생성 (조건이 false면 루프 탈출)
	gotoFIdx := l.Emitter.Emit(ir.OpGotoF, condAddr, 0, 0)
	l.CtrlCtx.Push(gotoFIdx)
}

// ExitWhileBlock - WHILE 루프 본문 끝
func (l *CompilerListener) ExitWhileBlock(ctx *gen.WhileBlockContext) {
	gotoFIdx := l.CtrlCtx.Pop()   // GotoF 인덱스
	loopStart := l.CtrlCtx.Pop()  // 루프 시작 지점

	// 루프 시작으로 무조건 점프
	l.Emitter.Emit(ir.OpGoto, 0, 0, VirtualAddress(loopStart))

	// GotoF 패치 (루프 탈출 지점으로)
	l.Emitter.Quads[gotoFIdx].Res = VirtualAddress(len(l.Emitter.Quads))
}
