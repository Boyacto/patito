// internal/vm/value.go
package vm

type ValueKind int

const (
	ValInt ValueKind = iota
	ValFloat
	ValBool
	ValString
	ValVoid
)

type Value struct {
	Kind ValueKind
	I    int
	F    float64
	B    bool
	S    string
}

func Int(v int) Value       { return Value{Kind: ValInt, I: v} }
func Float(v float64) Value { return Value{Kind: ValFloat, F: v} }
func Bool(v bool) Value     { return Value{Kind: ValBool, B: v} }
func String(v string) Value { return Value{Kind: ValString, S: v} }
