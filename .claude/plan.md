# Patito 컴파일러 핵심 기능 구현 계획

## 개요

Patito 컴파일러를 완전히 동작하도록 만들기 위한 3단계 구현 계획입니다.

**목표 테스트:** Factorial과 Fibonacci 계산 (main 버전, 반복문 함수 버전, 재귀 함수 버전)

**타입 지원:** int, float 둘 다 완전 지원

**연산자:** 산술(+,-,*,/), 관계(==, !=, <, >, <=, >=)

## 구현 전략

### 0단계: Grammar 정리 (CRITICAL - 먼저 수행)
**목표:** 중복 중괄호 제거, funcBody 통일

### 1단계: 표현식 + 할당 + Print
**목표:** `x = 10 + 5 * 2; print(x);` 실행 가능

### 2단계: 제어 흐름 (if, while)
**목표:** Factorial/Fibonacci (main 버전) 실행 가능

### 3단계: 함수 (파라미터, 호출, 리턴)
**목표:** Factorial/Fibonacci (함수 버전, 재귀 버전) 실행 가능

---

## 0단계: Grammar 정리 및 Main Goto 수정

### 문제 분석

**현재 Grammar의 문제:**
```antlr
funcDecl
  : (VOID | typeSpec) ID LPAREN paramListOpt RPAREN LBRACE varsOpt body RBRACE SEMI
  ;

body
  : LBRACE statement* RBRACE
  ;
```

**문제점:**
1. 함수는 `{ varsOpt body }` 구조인데, body 자체가 또 `{ statement* }`
2. 올바른 형식: `int f() { vars ... ; { statements } }` ← 이중 중괄호!
3. 하지만 테스트 파일들은 `int f() { statements }` 형식으로 작성됨
4. Parser가 statements를 varsOpt의 일부로 오인식 → `"TypeSpec is nil in VarGroup, context text: 'sum='"`

**무한 루프 원인:**
1. `EnterProgram` (line 61): `OpGoto` 생성 → `Res=0` (미정)
2. `EnterBody` (line 71-75): parent가 `ProgramContext`이면 `MainStart = len(Quads)` 설정
3. **문제**: main body가 제대로 파싱되지 않아 `MainStart`가 `0`으로 남음
4. `ExitProgram` (line 67): `Quads[MainQuad0].Res = MainStart` → `Res=0`
5. **결과**: Quad 0이 자기 자신으로 점프 → 무한 루프

---

### 해결 방법: funcBody Rule 통일

#### Step 1: Grammar 수정 (10분)
**파일:** `c:\dev\patito\internal\frontend\grammar\Patito.g4`

**현재 Grammar:**
```antlr
program
  : PROGRAM ID SEMI varsOpt funcsOpt MAIN body END EOF
  ;

funcDecl
  : (VOID | typeSpec) ID LPAREN paramListOpt RPAREN LBRACE varsOpt body RBRACE SEMI
  ;

body
  : LBRACE statement* RBRACE
  ;
```

**수정 후:**
```antlr
program
  : PROGRAM ID SEMI varsOpt funcsOpt MAIN funcBody END EOF
  ;

funcDecl
  : (VOID | typeSpec) ID LPAREN paramListOpt RPAREN funcBody SEMI
  ;

funcBody
  : LBRACE varsOpt statement* RBRACE
  ;

// body rule은 statement 내부에서만 사용 (중첩 블록용)
body
  : LBRACE statement* RBRACE
  ;
```

**장점:**
- 함수와 main이 동일한 구조 (`funcBody`) 사용
- 중복 중괄호 제거
- Parser 혼란 제거
- Listener 로직 단순화

---

#### Step 2: Listener 수정 (15분)
**파일:** `c:\dev\patito\internal\semantics\listener.go`

**현재 코드:**
```go
// EnterBody detects if we're entering the main body
func (l *CompilerListener) EnterBody(ctx *gen.BodyContext) {
    // Check if parent is ProgramContext (main body)
    if _, ok := ctx.GetParent().(*gen.ProgramContext); ok {
        l.MainStart = len(l.Emitter.Quads)
    }
}
```

**수정 후:**
```go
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
```

**기존 EnterFuncDecl 수정:**
```go
func (l *CompilerListener) EnterFuncDecl(ctx *gen.FuncDeclContext) {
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
    // QuadStart는 EnterFuncBody에서 설정됨 (삭제)
    // l.CurrentFunc.QuadStart = len(l.Emitter.Quads)

    // 파라미터 처리
    paramListOpt := ctx.ParamListOpt()
    // ... (기존 코드 유지)
}
```

---

#### Step 3: ANTLR 재생성 (5분)
**작업:**
```bash
cd c:\dev\patito
"C:\Program Files\Microsoft\jdk-17.0.17.10-hotspot\bin\java.exe" -jar tools/antlr-4.13.2-complete.jar -Dlanguage=Go -listener -package gen -o internal/frontend/gen internal/frontend/grammar/Patito.g4
```

---

#### Step 4: Test 파일 수정 (10분)

**기존 test 파일들은 이제 올바른 형식:**
```patito
int getValue() {
    return 42 ;
}
```

**이전에 중괄호를 추가했던 파일들 원복:**
```patito
int add(a : int, b : int) {
    vars sum : int ;
    sum = a + b ;
    return sum ;
}
```

---

#### Step 5: 검증 (10분)

**테스트 1: Simple Return**
```patito
program test_return ;
vars result : int ;

int getValue() {
    return 42 ;
} ;

main {
    result = getValue() ;
    print(result) ;
}
end
```

**예상 Quad 구조:**
```
Quad 0: GOTO <main_start>   // Res가 0이 아닌 실제 main 시작 주소
Quad 1: OpReturn 9000, 0, 0  // getValue 함수
Quad 2: OpENDFunc
Quad 3: OpERA               // main 시작
Quad 4: OpGOSUB 1
Quad 5: OpAssign 0xFFFF, 0, 1000
Quad 6: OpPrint 1000
```

**검증 포인트:**
- Quad[0].Res != 0 (무한 루프 아님)
- MainStart가 올바르게 설정됨
- 함수 QuadStart가 올바르게 설정됨

---

### 파일 수정 요약

| 파일 | 작업 내용 |
|------|----------|
| `c:\dev\patito\internal\frontend\grammar\Patito.g4` | funcBody rule 추가, program/funcDecl 수정 |
| `c:\dev\patito\internal\semantics\listener.go` | EnterFuncBody 추가, EnterFuncDecl 수정 |
| Test files | 중괄호 정리 (필요시) |

**총 예상 시간:** 50분

---

### 중요 설계 결정

1. **funcBody 통일:**
   - `funcBody: LBRACE varsOpt statement* RBRACE`
   - main과 함수 모두 동일한 구조 사용
   - 중복 레이어 제거

2. **body vs funcBody:**
   - `funcBody`: 함수/main 본문 (vars 허용)
   - `body`: statement 내부 중첩 블록 (vars 불허)

3. **QuadStart 설정 시점:**
   - 기존: `EnterFuncDecl`에서 설정 → 함수 선언 시작점
   - 수정: `EnterFuncBody`에서 설정 → 함수 body 시작점 (올바름)

4. **MainStart 설정:**
   - `EnterFuncBody`에서 parent가 `ProgramContext`일 때 설정
   - 확실하게 main body 시작점을 잡음

---

## 1단계: 표현식 + 할당 + Print

### 1.1 SemanticCube 완전 구현
**파일:** `internal\semantics\types.go`

**작업:**
- int/float 모든 조합의 산술 연산 규칙 추가
- int/float 관계 연산 규칙 추가 (결과는 TypeBool)
- `Lookup(left, right TypeTag, op string) (TypeTag, error)` 메서드 추가

**코드 예시:**
```go
func NewSemanticCube() SemanticCube {
    cube := make(SemanticCube)

    // int op int
    cube[TypeInt] = map[TypeTag]map[string]TypeTag{
        TypeInt: {
            "+": TypeInt, "-": TypeInt, "*": TypeInt, "/": TypeInt,
            "==": TypeBool, "!=": TypeBool, "<": TypeBool,
            ">": TypeBool, "<=": TypeBool, ">=": TypeBool,
        },
        TypeFloat: {
            "+": TypeFloat, "-": TypeFloat, "*": TypeFloat, "/": TypeFloat,
            "==": TypeBool, "!=": TypeBool, "<": TypeBool,
            ">": TypeBool, "<=": TypeBool, ">=": TypeBool,
        },
    }

    // float op float/int (동일한 패턴)
    cube[TypeFloat] = map[TypeTag]map[string]TypeTag{...}

    return cube
}

func (sc SemanticCube) Lookup(left, right TypeTag, op string) (TypeTag, error) {
    if m1, ok := sc[left]; ok {
        if m2, ok := m1[right]; ok {
            if resultType, ok := m2[op]; ok {
                return resultType, nil
            }
        }
    }
    return TypeVoid, fmt.Errorf("type mismatch: %v %s %v", left, op, right)
}
```

### 1.2 ConstTable 개선
**파일:** `internal\semantics\const_table.go`

**작업:**
- `ConstEntry` 구조체 추가 (Value, Type, Addr)
- `entries []ConstEntry` 필드 추가 (VM이 로드할 때 사용)
- `Add(value interface{}, typ TypeTag, addr VirtualAddress)` 시그니처 변경
- `All() []ConstEntry` 메서드 추가

### 1.3 표현식/리터럴 처리 핸들러
**파일:** `internal\semantics\listener.go`

**작업:**
- `TypeStack []TypeTag` 필드를 CompilerListener에 추가
- `ExitLiteral()` 핸들러 구현:
  - INT_LIT, FLOAT_LIT, STRING_LIT 처리
  - ConstTable에 추가 (없으면)
  - ExprCtx.Push(addr), TypeStack.append(typ)

- `ExitExpr()` 핸들러 구현:
  - **변수 ID 케이스**: VarTable에서 조회 → Push
  - **이항 연산 케이스**: 양쪽 pop → SemanticCube.Lookup → temp 생성 → Quad 발급 → Push
  - **sign? ID 케이스**: unary minus 처리

- `newTemp(t TypeTag) VirtualAddress` 헬퍼 추가

**핵심 로직:**
```go
func (l *CompilerListener) ExitExpr(ctx *gen.ExprContext) {
    // 변수 ID
    if ctx.ID() != nil {
        name := ctx.ID().GetText()
        ve := l.lookupVar(name)  // local → global 순서
        l.ExprCtx.Push(ve.Addr)
        l.TypeStack = append(l.TypeStack, ve.Type)
    }

    // 이항 연산: expr op expr
    if len(ctx.AllExpr()) == 2 {
        rightType := l.TypeStack[len(l.TypeStack)-1]
        l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
        rightAddr := l.ExprCtx.Pop()

        leftType := l.TypeStack[len(l.TypeStack)-1]
        l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
        leftAddr := l.ExprCtx.Pop()

        op := extractOperator(ctx)  // "+", "-", etc.

        cube := l.ExprCtx.Cube.(SemanticCube)
        resultType, err := cube.Lookup(leftType, rightType, op)
        if err != nil { panic(err) }

        tempAddr := l.newTemp(resultType)
        opCode := mapToOpCode(op)  // OpAdd, OpSub, etc.
        l.Emitter.Emit(opCode, leftAddr, rightAddr, tempAddr)

        l.ExprCtx.Push(tempAddr)
        l.TypeStack = append(l.TypeStack, resultType)
    }
}
```

### 1.4 할당문 핸들러
**파일:** `internal\semantics\listener.go`

**작업:**
```go
func (l *CompilerListener) ExitAssign(ctx *gen.AssignContext) {
    name := ctx.ID().GetText()
    ve := l.lookupVar(name)

    exprType := l.TypeStack[len(l.TypeStack)-1]
    l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
    exprAddr := l.ExprCtx.Pop()

    // 타입 체크
    if ve.Type != exprType {
        panic("type mismatch")
    }

    l.Emitter.Emit(ir.OpAssign, exprAddr, 0, ve.Addr)
}
```

### 1.5 Print 핸들러
**파일:** `internal\semantics\listener.go`

**작업:**
```go
func (l *CompilerListener) ExitPrintStmt(ctx *gen.PrintStmtContext) {
    argCount := len(ctx.PrintArgs().AllExpr())

    // 역순으로 pop
    for i := argCount - 1; i >= 0; i-- {
        l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
        addr := l.ExprCtx.Pop()
        l.Emitter.Emit(ir.OpPrint, addr, 0, 0)
    }
}
```

### 1.6 VM 메모리 세그먼트 구분
**파일:** `internal\vm\vm.go`

**작업:**
- `getSegment(addr) string` 헬퍼 구현:
  - 1000-4999: global
  - 5000-8999: local
  - 9000-12999: const
  - 13000-16999: tempGlobal
  - 17000-20999: tempLocal

- `read(addr)`, `write(addr, val)` 재구현:
  - global/tempGlobal → vm.Globals
  - const → vm.Consts
  - local/tempLocal → CallStack.Top().Local (없으면 Globals)

### 1.7 VM OpCode 구현 (산술, 할당, print)
**파일:** `internal\vm\vm.go`

**작업:**
```go
case ir.OpAssign:
    val := vm.read(q.Arg1)
    vm.write(q.Res, val)

case ir.OpAdd:
    left, right := vm.read(q.Arg1), vm.read(q.Arg2)
    var result Value
    if left.Kind == ValInt && right.Kind == ValInt {
        result = Int(left.I + right.I)
    } else {
        result = Float(vm.toFloat(left) + vm.toFloat(right))
    }
    vm.write(q.Res, result)

case ir.OpSub, ir.OpMul, ir.OpDiv: // 유사하게 구현

case ir.OpPrint:
    val := vm.read(q.Arg1)
    fmt.Println(val)  // Int, Float, Bool, String별 출력
```

### 1.8 obj.Load() 구현
**파일:** `internal\obj\encode.go`

**작업:**
```go
func Load(filename string) (*Program, error) {
    f, err := os.Open(filename)
    if err != nil { return nil, err }
    defer f.Close()

    var prog Program
    dec := json.NewDecoder(f)
    if err := dec.Decode(&prog); err != nil {
        return nil, err
    }
    return &prog, nil
}
```

### 1.9 VM 초기화 개선
**파일:** `internal\vm\vm.go`

**작업:**
- NewVM()에서 ConstTable.All()을 순회하며 vm.Consts에 로드

### 1.10 테스트
**테스트 파일:** `test_stage1_arithmetic.patito`
```
program arithmetic ;
vars x, y, z : int ;
main {
    x = 10 ;
    y = 5 ;
    z = x + y * 2 ;
    print(z) ;  // 20
}
end
```

---

## 2단계: 제어 흐름 (if, while)

### 2.1 OpCode 확장
**파일:** `internal\ir\opcode.go`

**작업:**
- 관계 연산자 OpCode 세분화 추가:
  - OpEQ (==), OpNE (!=), OpLT (<), OpGT (>), OpLE (<=), OpGE (>=)

### 2.2 ControlFlowContext 메서드
**파일:** `internal\ir\expr_stack.go`

**작업:**
```go
func (cfc *ControlFlowContext) Push(quadIdx int)
func (cfc *ControlFlowContext) Pop() int
func (cfc *ControlFlowContext) Top() int
```

### 2.3 if/else 핸들러
**파일:** `internal\semantics\listener.go`

**작업:**
```go
func (l *CompilerListener) EnterIfBlock(ctx *gen.IfBlockContext) {
    // 조건식 결과 pop
    condAddr := l.ExprCtx.Pop()
    condType := l.TypeStack[len(l.TypeStack)-1]
    l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]

    // GotoF 생성 (목적지 미정)
    gotoFIdx := l.Emitter.Emit(ir.OpGotoF, condAddr, 0, 0)
    l.CtrlCtx.Push(gotoFIdx)
}

func (l *CompilerListener) ExitIfBlock(ctx *gen.IfBlockContext) {
    parent := ctx.GetParent().(*gen.ConditionContext)

    if parent.ELSE() != nil {
        // else가 있음: Goto 생성
        gotoIdx := l.Emitter.Emit(ir.OpGoto, 0, 0, 0)

        // GotoF 패치
        gotoFIdx := l.CtrlCtx.Pop()
        l.Emitter.Quads[gotoFIdx].Res = VirtualAddress(len(l.Emitter.Quads))

        l.CtrlCtx.Push(gotoIdx)
    } else {
        // else 없음: GotoF 패치
        gotoFIdx := l.CtrlCtx.Pop()
        l.Emitter.Quads[gotoFIdx].Res = VirtualAddress(len(l.Emitter.Quads))
    }
}

func (l *CompilerListener) ExitElseBlock(ctx *gen.ElseBlockContext) {
    // Goto 패치
    gotoIdx := l.CtrlCtx.Pop()
    l.Emitter.Quads[gotoIdx].Res = VirtualAddress(len(l.Emitter.Quads))
}
```

### 2.4 while 핸들러
**파일:** `internal\semantics\listener.go`

**작업:**
```go
func (l *CompilerListener) EnterCycle(ctx *gen.CycleContext) {
    // 루프 시작 지점 저장
    loopStart := len(l.Emitter.Quads)
    l.CtrlCtx.Push(loopStart)
}

func (l *CompilerListener) EnterWhileBlock(ctx *gen.WhileBlockContext) {
    // 조건식 결과 pop
    condAddr := l.ExprCtx.Pop()
    l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]

    // GotoF 생성
    gotoFIdx := l.Emitter.Emit(ir.OpGotoF, condAddr, 0, 0)
    l.CtrlCtx.Push(gotoFIdx)
}

func (l *CompilerListener) ExitWhileBlock(ctx *gen.WhileBlockContext) {
    gotoFIdx := l.CtrlCtx.Pop()
    loopStart := l.CtrlCtx.Pop()

    // 루프 시작으로 Goto
    l.Emitter.Emit(ir.OpGoto, 0, 0, VirtualAddress(loopStart))

    // GotoF 패치
    l.Emitter.Quads[gotoFIdx].Res = VirtualAddress(len(l.Emitter.Quads))
}
```

### 2.5 관계 연산자 VM 구현
**파일:** `internal\vm\vm.go`

**작업:**
```go
case ir.OpEQ:
    left, right := vm.read(q.Arg1), vm.read(q.Arg2)
    result := vm.compare(left, right) == 0
    vm.write(q.Res, Bool(result))

case ir.OpNE, ir.OpLT, ir.OpGT, ir.OpLE, ir.OpGE: // 유사하게

case ir.OpGotoF:
    cond := vm.read(q.Arg1)
    if !cond.B {
        vm.IP = int(q.Res)
    }

// compare 헬퍼
func (vm *VM) compare(left, right Value) int {
    if left.Kind == ValInt && right.Kind == ValInt {
        if left.I < right.I { return -1 }
        if left.I > right.I { return 1 }
        return 0
    }
    // float 비교도 구현
}
```

### 2.6 ExitExpr에서 관계 연산자 매핑
**파일:** `internal\semantics\listener.go`

**작업:**
- "==" → OpEQ, "!=" → OpNE, "<" → OpLT 등으로 매핑

### 2.7 테스트
**테스트 파일:** `test_stage2_factorial.patito`
```
program factorial ;
vars n, result, i : int ;
main {
    n = 5 ;
    result = 1 ;
    i = 1 ;
    while (i <= n) do {
        result = result * i ;
        i = i + 1 ;
    } ;
    print(result) ;  // 120
}
end
```

---

## 3단계: 함수 (파라미터, 호출, 리턴)

### 3.1 파라미터 처리
**파일:** `internal\semantics\listener.go`

**작업:**
- EnterFuncDecl()에서 ParamList 순회:
  - 각 파라미터를 로컬 변수로 추가
  - FunctionEntry.Params에 타입 기록

### 3.2 함수 호출 핸들러
**파일:** `internal\semantics\listener.go`

**작업:**
```go
func (l *CompilerListener) ExitFcall(ctx *gen.FcallContext) {
    funcName := ctx.ID().GetText()
    fn := l.DirFunc.Get(funcName)

    // 인자 개수 확인
    argCount := len(ctx.ArgListOpt().ArgList().AllExpr())

    // ERA
    l.Emitter.Emit(ir.OpERA, 0, 0, VirtualAddress(fn.QuadStart))

    // 인자들 pop → Param quad 생성
    for i := argCount - 1; i >= 0; i-- {
        argType := l.TypeStack[len(l.TypeStack)-1]
        l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
        argAddr := l.ExprCtx.Pop()

        // 타입 체크
        if argType != fn.Params[i] { panic("type mismatch") }

        l.Emitter.Emit(ir.OpParam, argAddr, 0, VirtualAddress(i))
    }

    // GOSUB
    l.Emitter.Emit(ir.OpGOSUB, 0, 0, VirtualAddress(fn.QuadStart))

    // 리턴값 처리
    if fn.Return != TypeVoid {
        tempAddr := l.newTemp(fn.Return)
        // 특별한 주소 0xFFFF: ReturnRegister 의미
        l.Emitter.Emit(ir.OpAssign, VirtualAddress(0xFFFF), 0, tempAddr)
        l.ExprCtx.Push(tempAddr)
        l.TypeStack = append(l.TypeStack, fn.Return)
    }
}
```

### 3.3 Return 핸들러
**파일:** `internal\semantics\listener.go`

**작업:**
```go
func (l *CompilerListener) ExitReturnStmt(ctx *gen.ReturnStmtContext) {
    if ctx.Expr() != nil {
        retType := l.TypeStack[len(l.TypeStack)-1]
        l.TypeStack = l.TypeStack[:len(l.TypeStack)-1]
        retAddr := l.ExprCtx.Pop()

        // 타입 체크
        if l.CurrentFunc.Return != retType { panic("type mismatch") }

        l.Emitter.Emit(ir.OpReturn, retAddr, 0, 0)
    } else {
        l.Emitter.Emit(ir.OpReturn, 0, 0, 0)
    }
}
```

### 3.4 VM 함수 OpCode 구현
**파일:** `internal\vm\vm.go`

**작업:**
- VM에 `ReturnRegister Value` 필드 추가

```go
case ir.OpERA:
    ar := ActivationRecord{
        Local: NewMemory(),
        IPRet: 0,
    }
    vm.CallStack.Push(ar)

case ir.OpParam:
    argVal := vm.read(q.Arg1)
    paramIdx := int(q.Res)
    ar := vm.CallStack.Top()
    paramAddr := Address(5000 + paramIdx)
    ar.Local.Set(paramAddr, argVal)

case ir.OpGOSUB:
    ar := vm.CallStack.Top()
    ar.IPRet = vm.IP
    vm.IP = int(q.Res)

case ir.OpReturn:
    if q.Arg1 != 0 {
        vm.ReturnRegister = vm.read(q.Arg1)
    }
    ar := vm.CallStack.Pop()
    vm.IP = ar.IPRet

case ir.OpENDFunc:
    if len(vm.CallStack.frames) > 0 {
        ar := vm.CallStack.Pop()
        vm.IP = ar.IPRet
    }
```

- read() 수정:
  - addr == 0xFFFF이면 ReturnRegister 반환

### 3.5 테스트
**테스트 파일:** `test_stage3_factorial_recursive.patito`
```
program factorial_recursive ;
vars n, result : int ;

int factorial(n : int) {
    vars temp : int ;
    if (n <= 1) {
        return 1 ;
    } else {
        temp = factorial(n - 1) ;
        return n * temp ;
    }
} ;

main {
    n = 5 ;
    result = factorial(n) ;
    print(result) ;  // 120
}
end
```

---

## 핵심 파일 목록

### 수정할 파일 (우선순위 순)
1. **`internal\semantics\listener.go`** - 핵심 구현 (80%)
   - ExitLiteral, ExitExpr, ExitAssign, ExitPrintStmt (1단계)
   - if/while 핸들러 (2단계)
   - 함수 호출/리턴 핸들러 (3단계)

2. **`internal\semantics\types.go`** - SemanticCube 완전 구현 (1단계)

3. **`internal\vm\vm.go`** - VM 실행 엔진 (모든 단계)
   - read/write 세그먼트 구분 (1단계)
   - 산술 OpCode (1단계)
   - 관계/제어흐름 OpCode (2단계)
   - 함수 OpCode (3단계)

4. **`internal\semantics\const_table.go`** - ConstEntry 추가 (1단계)

5. **`internal\ir\opcode.go`** - 관계 연산자 추가 (2단계)

6. **`internal\ir\expr_stack.go`** - ControlFlowContext 메서드 (2단계)

7. **`internal\obj\encode.go`** - Load() 구현 (1단계)

8. **`internal\vm\value.go`** - 헬퍼 함수 추가 (1단계)

---

## 구현 순서 체크리스트

### 1단계 (8-10시간)
- [ ] SemanticCube 완전 구현
- [ ] ConstTable 개선
- [ ] ExitLiteral 핸들러
- [ ] ExitExpr 핸들러 (변수/이항연산)
- [ ] ExitAssign 핸들러
- [ ] ExitPrintStmt 핸들러
- [ ] VM read/write 세그먼트 구분
- [ ] VM 산술 OpCode 구현
- [ ] obj.Load() 구현
- [ ] 테스트: arithmetic

### 2단계 (4-6시간) - READY TO IMPLEMENT
- [ ] OpCode 관계 연산자 추가
- [ ] ControlFlowContext 메서드
- [ ] if/else 핸들러
- [ ] while 핸들러
- [ ] VM 관계 연산자 구현
- [ ] VM GotoF 구현 (이미 완료됨)
- [ ] 테스트: factorial, fibonacci (main)

### 3단계 (6-8시간)
- [ ] 파라미터 처리
- [ ] ExitFcall 핸들러
- [ ] ExitReturnStmt 핸들러
- [ ] VM 함수 OpCode 구현
- [ ] VM ReturnRegister 추가
- [ ] 테스트: factorial/fibonacci (함수/재귀)

**총 예상 시간: 18-24시간**

---

## 2단계 상세 구현 계획 (Stage 2 Detailed Implementation Plan)

### 현재 상태 (Current State - Stage 1 Complete)

✅ **완료된 항목:**
- SemanticCube with relational operator type checking (TypeBool 반환)
- ExprCtx, TypeStack 완전 동작
- OpGoto, OpGotoF VM 구현 완료
- CtrlCtx 초기화됨 (하지만 사용 안됨)
- 산술/할당/print 모두 동작

❌ **Stage 2를 위해 필요한 항목:**
- OpRelOp의 VM 실행 핸들러 (현재 없음)
- ControlFlowContext의 Push/Pop/Top 메서드 (현재 없음)
- if/else/while 리스너 핸들러 (현재 없음)
- 관계 연산자 OpCode 세분화 (현재 통합된 OpRelOp만 존재)

---

### 구현 순서 (Implementation Order)

#### Step 1: OpCode 세분화 (5분)
**파일:** `c:\dev\patito\internal\ir\opcode.go`

**현재 상태:** OpRelOp (통합 opcode) 하나만 존재

**작업:**
```go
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
    OpGotoV

    // 입출력
    OpPrint

    // 함수/모듈
    OpERA
    OpParam
    OpGOSUB
    OpENDFunc

    // 기타
    OpReturn
)
```

**Note:** OpRelOp를 제거하고 6개의 별도 opcode로 교체

---

#### Step 2: ControlFlowContext 메서드 추가 (10분)
**파일:** `c:\dev\patito\internal\ir\expr_stack.go`

**현재 상태:**
```go
type ControlFlowContext struct {
    JumpStack []int  // 정의만 있고 메서드 없음
}
```

**추가 메서드:**
```go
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
```

---

#### Step 3: ExitExpr 수정 - 관계 연산자 매핑 (15분)
**파일:** `c:\dev\patito\internal\semantics\listener.go`

**현재 상태 (lines 291-297):**
```go
case "==", "!=", "<", ">", "<=", ">=":
    opCode = ir.OpRelOp  // 통합 opcode 사용
```

**수정 후:**
```go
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
```

**중요:** 이미 SemanticCube는 관계 연산자가 TypeBool을 반환하도록 설정되어 있음

---

#### Step 4: If/Else 핸들러 추가 (30분)
**파일:** `c:\dev\patito\internal\semantics\listener.go`

**Grammar rules (참고):**
```
condition: IF LPAREN expr RPAREN ifBlock (ELSE elseBlock)? ;
ifBlock: body ;
elseBlock: body ;
```

**새 핸들러 3개 추가:**

```go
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
```

---

#### Step 5: While 핸들러 추가 (30분)
**파일:** `c:\dev\patito\internal\semantics\listener.go`

**Grammar rules (참고):**
```
cycle: WHILE LPAREN expr RPAREN DO whileBlock SEMI ;
whileBlock: body ;
```

**새 핸들러 3개 추가:**

```go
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
```

---

#### Step 6: VM 관계 연산자 구현 (45분)
**파일:** `c:\dev\patito\internal\vm\vm.go`

**현재 상태:** OpGotoF는 이미 구현됨 (lines 116-120), 하지만 관계 연산자 실행 핸들러 없음

**추가 작업:**

##### 6.1 비교 헬퍼 메서드 추가 (파일 끝부분)

```go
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
```

##### 6.2 관계 연산자 OpCode 케이스 추가 (Run() switch 내부)

```go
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
```

**Note:** OpGotoF는 이미 완전히 구현되어 있으므로 수정 불필요

---

#### Step 7: 테스트 파일 작성 및 실행 (30분)

##### Test 1: Factorial (Iterative)
**파일:** `test_factorial.patito`

```patito
program factorial ;
vars n, result, i : int ;
main {
    n = 5 ;
    result = 1 ;
    i = 1 ;
    while (i <= n) do {
        result = result * i ;
        i = i + 1 ;
    } ;
    print(result) ;
}
end
```

**예상 출력:** `120`

##### Test 2: Fibonacci (Iterative)
**파일:** `test_fibonacci.patito`

```patito
program fibonacci ;
vars n, a, b, temp, i : int ;
main {
    n = 10 ;
    a = 0 ;
    b = 1 ;
    i = 0 ;

    while (i < n) do {
        print(a) ;
        temp = a + b ;
        a = b ;
        b = temp ;
        i = i + 1 ;
    } ;
}
end
```

**예상 출력:** `0, 1, 1, 2, 3, 5, 8, 13, 21, 34`

##### Test 3: If/Else
**파일:** `test_if_else.patito`

```patito
program test_if ;
vars x, y : int ;
main {
    x = 10 ;
    y = 5 ;

    if (x > y) {
        print(1) ;
    } else {
        print(0) ;
    } ;

    if (x < y) {
        print(1) ;
    } else {
        print(0) ;
    } ;
}
end
```

**예상 출력:** `1, 0`

##### 테스트 실행 커맨드:
```bash
go build ./cmd/patitoc && go build ./cmd/patitovm
./patitoc.exe test_factorial.patito test_factorial.pobj && ./patitovm.exe test_factorial.pobj
./patitoc.exe test_fibonacci.patito test_fibonacci.pobj && ./patitovm.exe test_fibonacci.pobj
./patitoc.exe test_if_else.patito test_if_else.pobj && ./patitovm.exe test_if_else.pobj
```

---

### 파일 수정 요약 (Files to Modify)

| 파일 | 라인 수정 | 작업 내용 |
|------|----------|----------|
| `c:\dev\patito\internal\ir\opcode.go` | +6 opcodes | OpEQ, OpNE, OpLT, OpGT, OpLE, OpGE 추가 |
| `c:\dev\patito\internal\ir\expr_stack.go` | +20 lines | Push/Pop/Top 메서드 3개 추가 |
| `c:\dev\patito\internal\semantics\listener.go` | +80 lines | 6개 핸들러 추가, ExitExpr 수정 |
| `c:\dev\patito\internal\vm\vm.go` | +80 lines | 6개 OpCode 케이스 + 2개 헬퍼 메서드 |

**총 라인 수:** ~186 lines

---

### 잠재적 문제점 및 해결 방안

1. **문제:** TypeBool 값이 temp 변수로 저장될 때 주소 할당
   - **해결:** newTemp(TypeBool)이 이미 구현되어 있음 (AddressAllocator 사용)

2. **문제:** OpGotoF가 boolean 값을 올바르게 읽는지 확인 필요
   - **해결:** 이미 구현됨 (vm.go line 116-120), read()가 모든 세그먼트 처리

3. **문제:** 중첩된 if/while 지원
   - **해결:** JumpStack이 스택 구조라서 자동 지원됨 (LIFO)

4. **문제:** 부모 컨텍스트 접근 (ExitIfBlock에서 ELSE 유무 확인)
   - **해결:** ANTLR의 ctx.GetParent() 사용 (이미 검증된 패턴)

---

### 구현 예상 시간

- Step 1 (OpCode): 5분
- Step 2 (ControlFlowContext): 10분
- Step 3 (ExitExpr 수정): 15분
- Step 4 (If/Else 핸들러): 30분
- Step 5 (While 핸들러): 30분
- Step 6 (VM 구현): 45분
- Step 7 (테스트): 30분

**총 예상 시간:** 약 2.5-3시간

---

## 3단계 상세 구현 계획 (Stage 3 Detailed Implementation Plan)

### 현재 상태 (Current State - Stage 2 Complete)

✅ **완료된 항목:**
- Stage 1: 표현식, 할당, print 완전 동작
- Stage 2: if/else, while 완전 동작
- 관계 연산자 (==, !=, <, >, <=, >=) 완전 구현
- 기본 함수 선언 인식 (EnterFuncDecl, ExitFuncDecl)
- OpENDFunc 생성됨
- CallStack 구조 존재 (Push/Pop/Top/Depth)
- ActivationRecord 기본 구조 (Local memory, IPRet)

❌ **Stage 3를 위해 필요한 항목:**
- 파라미터 타입 추출 및 FunctionEntry.Params 채우기
- ExitFcall 핸들러 (함수 호출)
- ExitReturnStmt 핸들러 (리턴문)
- OpParam VM 구현 (skeleton만 존재)
- OpReturn VM 구현 (핸들러 없음)
- OpERA 개선 (현재 partial)
- VM ReturnRegister 필드 추가
- 특수 주소 0xFFFF로 return 값 처리

---

### 구현 순서 (Implementation Order)

#### Step 1: FunctionEntry 확장 및 파라미터 처리 (25분)

**파일 1:** `c:\dev\patito\internal\semantics\symbols.go`

**현재 FunctionEntry (line 34):**
```go
type FunctionEntry struct {
    Name      string
    Return    TypeTag
    Params    []TypeTag
    VarTable  *VarTable
    QuadStart int
}
```

**추가할 필드:**
```go
type FunctionEntry struct {
    Name        string
    Return      TypeTag
    Params      []TypeTag
    ParamsAddrs []VirtualAddress  // NEW: 파라미터 주소 저장
    VarTable    *VarTable
    QuadStart   int
}
```

**파일 2:** `c:\dev\patito\internal\semantics\listener.go`

**현재 상태 (line 126):**
```go
// TODO: 파라미터 처리 (paramListOpt)
```

**추가 코드 (EnterFuncDecl 끝부분에 삽입):**
```go
func (l *CompilerListener) EnterFuncDecl(ctx *gen.FuncDeclContext) {
    // ... 기존 코드 ...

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

            // 로컬 주소 할당
            addr := l.AddrAlloc.NewLocal(paramType)

            // FunctionEntry에 타입과 주소 모두 저장
            l.CurrentFunc.Params = append(l.CurrentFunc.Params, paramType)
            l.CurrentFunc.ParamsAddrs = append(l.CurrentFunc.ParamsAddrs, addr)

            // 로컬 변수로 등록 (파라미터는 로컬 변수처럼 취급)
            if err := l.CurrentFunc.VarTable.AddVar(paramName, paramType, addr); err != nil {
                panic(err)
            }
        }
    }
}
```

**장점:**
- ParamsAddrs를 저장하므로 OpParam 실행 시 복잡한 주소 계산 불필요
- 파라미터 순서와 주소가 명확히 매핑됨 (fn.ParamsAddrs[i]가 i번째 파라미터 주소)
- 타입별 base + offset 계산 로직 제거 가능

---

#### Step 2: Return 문 핸들러 추가 (25분)
**파일:** `c:\dev\patito\internal\semantics\listener.go`

**새 핸들러 추가:**
```go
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
```

---

#### Step 3: 함수 호출 핸들러 추가 (45분)
**파일:** `c:\dev\patito\internal\semantics\listener.go`

**새 핸들러 추가 (복잡함):**
```go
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
```

**중요 설계 결정:**
- 특수 주소 `0xFFFF`를 return register로 사용
- 함수 호출 후 리턴값을 temp 변수에 복사
- fcall이 expression으로 사용될 수 있으므로 ExprCtx에 push

---

#### Step 4: VM ReturnRegister 추가 (10분)
**파일:** `c:\dev\patito\internal\vm\vm.go`

**VM 구조체 수정:**
```go
type VM struct {
    Program        *obj.Program
    IP             int
    Globals        *Memory
    Consts         *Memory
    CallStack      *CallStack
    ReturnRegister Value  // 리턴값 저장용 특수 레지스터
}
```

**NewVM 초기화:**
```go
func NewVM(p *obj.Program) *VM {
    vm := &VM{
        Program:        p,
        IP:             0,
        Globals:        NewMemory(),
        Consts:         NewMemory(),
        CallStack:      NewCallStack(),
        ReturnRegister: Value{Kind: ValVoid},  // 초기값
    }
    // ... 나머지 초기화 ...
}
```

---

#### Step 5: VM read() 수정 - 0xFFFF 처리 (10분)
**파일:** `c:\dev\patito\internal\vm\vm.go`

**read() 메서드에 특수 주소 처리 추가:**
```go
func (vm *VM) read(addr semantics.VirtualAddress) Value {
    // 특수 주소: ReturnRegister
    if addr == 0xFFFF {
        return vm.ReturnRegister
    }

    a := Address(addr)
    seg := vm.getSegment(addr)

    // ... 기존 세그먼트 처리 로직 ...
}
```

---

#### Step 6: OpParam 구현 (10분)
**파일:** `c:\dev\patito\internal\vm\vm.go`

**Run() switch 내부:**
```go
case ir.OpParam:
    // Arg1: 인자 값 주소
    // Res: 파라미터의 실제 로컬 주소 (fn.ParamsAddrs[i]에서 가져옴)
    argVal := vm.read(q.Arg1)
    paramAddr := Address(q.Res)

    // 현재 activation record의 local memory에 저장
    ar := vm.CallStack.Top()
    if ar == nil {
        panic("OpParam: no activation record")
    }

    ar.Local.Set(paramAddr, argVal)
```

**개선 사항:**
- ParamsAddrs 덕분에 복잡한 타입별 주소 계산 불필요
- Res 필드에 이미 올바른 주소가 들어있음
- 코드가 매우 단순해짐 (3줄)

---

#### Step 7: OpReturn 구현 (15분)
**파일:** `c:\dev\patito\internal\vm\vm.go`

**Run() switch에 새 case 추가:**
```go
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
```

**중요:** OpReturn은 activation record를 pop하고 IP를 복원함. OpENDFunc와 유사하지만 리턴값을 설정함.

---

#### Step 8: OpENDFunc 수정 (5분)
**파일:** `c:\dev\patito\internal\vm\vm.go`

**현재 구현 개선:**
```go
case ir.OpENDFunc:
    // 함수 끝에 도달 (explicit return 없이)
    // void 함수의 경우 자동으로 return
    vm.ReturnRegister = Value{Kind: ValVoid}

    if vm.CallStack.Depth() > 0 {
        ar := vm.CallStack.Pop()
        vm.IP = ar.IPRet
    }
```

---

#### Step 9: OpGOSUB 수정 (5분)
**파일:** `c:\dev\patito\internal\vm\vm.go`

**현재 구현 확인 및 개선:**
```go
case ir.OpGOSUB:
    // Res: 함수 시작 quad index
    if vm.CallStack.Depth() == 0 {
        panic("OpGOSUB: no activation record")
    }

    ar := vm.CallStack.Top()
    ar.IPRet = vm.IP  // 현재 IP 저장 (다음 명령)
    vm.IP = int(q.Res)  // 함수 시작으로 점프
```

**Note:** OpERA에서 이미 activation record를 push했으므로 여기서는 IPRet만 설정

---

#### Step 10: 테스트 파일 작성 (30분)

##### Test 1: Factorial (Function Version)
**파일:** `test_factorial_func.patito`

```patito
program factorial_func ;
vars result : int ;

int factorial(n : int) {
    vars i, temp : int ;
    temp = 1 ;
    i = 1 ;
    while (i <= n) do {
        temp = temp * i ;
        i = i + 1 ;
    } ;
    return temp ;
} ;

main {
    result = factorial(5) ;
    print(result) ;
}
end
```

**예상 출력:** `120`

##### Test 2: Fibonacci (Function Version)
**파일:** `test_fibonacci_func.patito`

```patito
program fibonacci_func ;
vars n, i : int ;

int fib(a : int, b : int) {
    vars result : int ;
    result = a + b ;
    return result ;
} ;

main {
    n = 10 ;
    vars a, b, temp, i : int ;
    a = 0 ;
    b = 1 ;
    i = 0 ;

    while (i < n) do {
        print(a) ;
        temp = fib(a, b) ;
        a = b ;
        b = temp ;
        i = i + 1 ;
    } ;
}
end
```

**예상 출력:** `0, 1, 1, 2, 3, 5, 8, 13, 21, 34`

##### Test 3: Factorial (Recursive Version)
**파일:** `test_factorial_recursive.patito`

```patito
program factorial_recursive ;
vars result : int ;

int factorial(n : int) {
    vars temp : int ;
    if (n <= 1) {
        return 1 ;
    } else {
        temp = factorial(n - 1) ;
        return n * temp ;
    } ;
} ;

main {
    result = factorial(5) ;
    print(result) ;
}
end
```

**예상 출력:** `120`

##### Test 4: Simple Function Call
**파일:** `test_simple_func.patito`

```patito
program simple_func ;
vars result : int ;

int add(a : int, b : int) {
    vars sum : int ;
    sum = a + b ;
    return sum ;
} ;

main {
    result = add(10, 20) ;
    print(result) ;
}
end
```

**예상 출력:** `30`

##### 테스트 실행 커맨드:
```bash
go build ./cmd/patitoc && go build ./cmd/patitovm

# Simple function
./patitoc.exe test_simple_func.patito test_simple_func.pobj && ./patitovm.exe test_simple_func.pobj

# Factorial (function)
./patitoc.exe test_factorial_func.patito test_factorial_func.pobj && ./patitovm.exe test_factorial_func.pobj

# Fibonacci (function)
./patitoc.exe test_fibonacci_func.patito test_fibonacci_func.pobj && ./patitovm.exe test_fibonacci_func.pobj

# Factorial (recursive)
./patitoc.exe test_factorial_recursive.patito test_factorial_recursive.pobj && ./patitovm.exe test_factorial_recursive.pobj
```

---

### 파일 수정 요약 (Files to Modify)

| 파일 | 라인 수정 | 작업 내용 |
|------|----------|----------|
| `c:\dev\patito\internal\semantics\symbols.go` | +1 field | FunctionEntry에 ParamsAddrs 필드 추가 |
| `c:\dev\patito\internal\semantics\listener.go` | +100 lines | EnterFuncDecl 파라미터 처리, ExitFcall, ExitReturnStmt 핸들러 |
| `c:\dev\patito\internal\vm\vm.go` | +50 lines | ReturnRegister 추가, OpParam/OpReturn 구현, read() 수정 |

**총 라인 수:** ~150 lines (ParamsAddrs 덕분에 감소)

---

### 잠재적 문제점 및 해결 방안

1. **문제:** 파라미터 주소 할당이 로컬 변수와 충돌할 수 있음
   - **해결:** AddressAllocator의 NewLocal()이 순차 할당하므로 파라미터를 먼저 등록하면 자동으로 처리됨

2. **문제:** 재귀 호출 시 스택 오버플로우
   - **해결:** CallStack이 무한 깊이 허용하지만, 테스트는 작은 깊이로 제한

3. **문제:** 리턴 타입이 float인 경우 파라미터 주소 계산 복잡
   - **해결:** ParamsAddrs 필드 추가로 완전히 해결됨. OpParam은 단순히 Res에서 주소를 읽기만 함

4. **문제:** fcall이 expression 내부에서 사용될 때 스택 관리
   - **해결:** ExitFcall에서 리턴값을 ExprCtx에 push하여 처리

5. **문제:** 함수 내부에서 다른 함수 호출 시 activation record 관리
   - **해결:** CallStack이 multiple frame 지원하므로 자동 처리

---

### 구현 예상 시간

- Step 1 (FunctionEntry 확장 + 파라미터 처리): 25분
- Step 2 (Return 핸들러): 25분
- Step 3 (Fcall 핸들러): 45분
- Step 4 (ReturnRegister 추가): 10분
- Step 5 (read() 수정): 10분
- Step 6 (OpParam 구현): 10분 (간소화됨)
- Step 7 (OpReturn 구현): 15분
- Step 8 (OpENDFunc 수정): 5분
- Step 9 (OpGOSUB 확인): 5분
- Step 10 (테스트 작성): 30분

**총 예상 시간:** 약 2.5-3시간 (ParamsAddrs 개선으로 단축됨)

---

### 중요 설계 결정 사항

1. **Return Value Convention:**
   - 특수 주소 0xFFFF를 ReturnRegister로 사용
   - 모든 리턴값은 이 주소로 전달됨

2. **Parameter Passing:**
   - 파라미터는 로컬 변수 테이블에 먼저 등록됨 (함수 내부에서 접근 가능)
   - FunctionEntry.ParamsAddrs에 각 파라미터의 실제 주소 저장
   - OpParam은 activation record의 Local memory에 저장
   - 파라미터 주소는 컴파일 시점에 결정되어 ParamsAddrs에 저장됨

3. **Function Call Sequence:**
   - ERA → PARAM(s) → GOSUB → (function execution) → RETURN/ENDFunc
   - Caller가 ERA 생성, PARAM으로 인자 전달, GOSUB으로 호출
   - Callee가 RETURN으로 값 반환, ENDFunc로 종료

4. **Activation Record Lifecycle:**
   - ERA: 생성 및 push
   - PARAM: 파라미터 저장
   - GOSUB: IPRet 설정 및 점프
   - RETURN/ENDFunc: pop 및 IP 복원
