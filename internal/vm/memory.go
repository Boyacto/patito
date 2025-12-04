// internal/vm/memory.go
package vm

type Address int

// dict 기반: 주소 → Value
type Memory struct {
	data map[Address]Value
}

func NewMemory() *Memory {
	return &Memory{
		data: make(map[Address]Value),
	}
}

func (m *Memory) Get(addr Address) Value {
	v, ok := m.data[addr]
	if !ok {
		// 디버깅하기 편하게 panic or 에러 처리
		return Value{Kind: ValVoid}
	}
	return v
}

func (m *Memory) Set(addr Address, v Value) {
	m.data[addr] = v
}
