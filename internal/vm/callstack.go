// internal/vm/callstack.go
package vm

type ActivationRecord struct {
	Local *Memory
	IPRet int // return address
}

type CallStack struct {
	frames []ActivationRecord
}

func NewCallStack() *CallStack {
	return &CallStack{frames: make([]ActivationRecord, 0)}
}

func (s *CallStack) Push(ar ActivationRecord) {
	s.frames = append(s.frames, ar)
}

func (s *CallStack) Pop() ActivationRecord {
	n := len(s.frames)
	if n == 0 {
		panic("empty call stack")
	}
	ar := s.frames[n-1]
	s.frames = s.frames[:n-1]
	return ar
}

func (s *CallStack) Top() *ActivationRecord {
	if len(s.frames) == 0 {
		return nil
	}
	return &s.frames[len(s.frames)-1]
}

func (s *CallStack) Depth() int {
	return len(s.frames)
}
