// internal/semantics/memory_layout.go
package semantics

import "patito/internal/core"

type SegmentKind int

const (
	SegGlobal SegmentKind = iota
	SegLocal
	SegConst
	SegTempGlobal
	SegTempLocal
)

type VirtualAddress = core.VirtualAddress

type AddressAllocator struct {
	globalBase     map[TypeTag]int
	localBase      map[TypeTag]int
	constBase      map[TypeTag]int
	tempGlobalBase map[TypeTag]int
	tempLocalBase  map[TypeTag]int

	globalNext     map[TypeTag]int
	localNext      map[TypeTag]int
	constNext      map[TypeTag]int
	tempGlobalNext map[TypeTag]int
	tempLocalNext  map[TypeTag]int
}

func NewAddressAllocator() *AddressAllocator {
	// 예: 1000~1999: global int, 2000~2999: global float, ... 이런 느낌으로 세팅
	return &AddressAllocator{
		globalBase: map[TypeTag]int{
			TypeInt:    1000,
			TypeFloat:  2000,
			TypeBool:   3000,
			TypeString: 4000,
		},
		localBase: map[TypeTag]int{
			TypeInt:    5000,
			TypeFloat:  6000,
			TypeBool:   7000,
			TypeString: 8000,
		},
		constBase: map[TypeTag]int{
			TypeInt:    9000,
			TypeFloat:  10000,
			TypeBool:   11000,
			TypeString: 12000,
		},
		tempGlobalBase: map[TypeTag]int{
			TypeInt:    13000,
			TypeFloat:  14000,
			TypeBool:   15000,
			TypeString: 16000,
		},
		tempLocalBase: map[TypeTag]int{
			TypeInt:    17000,
			TypeFloat:  18000,
			TypeBool:   19000,
			TypeString: 20000,
		},
		globalNext: map[TypeTag]int{
			TypeInt:    1000,
			TypeFloat:  2000,
			TypeBool:   3000,
			TypeString: 4000,
		},
		localNext: map[TypeTag]int{
			TypeInt:    5000,
			TypeFloat:  6000,
			TypeBool:   7000,
			TypeString: 8000,
		},
		constNext: map[TypeTag]int{
			TypeInt:    9000,
			TypeFloat:  10000,
			TypeBool:   11000,
			TypeString: 12000,
		},
		tempGlobalNext: map[TypeTag]int{
			TypeInt:    13000,
			TypeFloat:  14000,
			TypeBool:   15000,
			TypeString: 16000,
		},
		tempLocalNext: map[TypeTag]int{
			TypeInt:    17000,
			TypeFloat:  18000,
			TypeBool:   19000,
			TypeString: 20000,
		},
	}
}

func (a *AddressAllocator) NewGlobal(t TypeTag) VirtualAddress {
	addr := a.globalNext[t]
	a.globalNext[t]++
	return VirtualAddress(addr)
}

func (a *AddressAllocator) NewLocal(t TypeTag) VirtualAddress {
	addr := a.localNext[t]
	a.localNext[t]++
	return VirtualAddress(addr)
}

// 의사결정 포인트: global temp vs local temp를 분리
func (a *AddressAllocator) NewTempGlobal(t TypeTag) VirtualAddress {
	addr := a.tempGlobalNext[t]
	a.tempGlobalNext[t]++
	return VirtualAddress(addr)
}

func (a *AddressAllocator) NewTempLocal(t TypeTag) VirtualAddress {
	addr := a.tempLocalNext[t]
	a.tempLocalNext[t]++
	return VirtualAddress(addr)
}

func (a *AddressAllocator) NewConst(t TypeTag) VirtualAddress {
	addr := a.constNext[t]
	a.constNext[t]++
	return VirtualAddress(addr)
}
