// internal/semantics/const_table.go
package semantics

import "patito/internal/core"

type ConstEntry struct {
	Value interface{}           `json:"Value"`
	Type  TypeTag                `json:"Type"`
	Addr  core.VirtualAddress    `json:"Addr"`
}

type ConstTable struct {
	constants map[interface{}]core.VirtualAddress
	Entries   []ConstEntry `json:"Entries"`
}

func NewConstTable() *ConstTable {
	return &ConstTable{
		constants: make(map[interface{}]core.VirtualAddress),
		Entries:   make([]ConstEntry, 0),
	}
}

func (ct *ConstTable) Add(value interface{}, typ TypeTag, addr core.VirtualAddress) {
	if _, exists := ct.constants[value]; !exists {
		ct.constants[value] = addr
		ct.Entries = append(ct.Entries, ConstEntry{
			Value: value,
			Type:  typ,
			Addr:  addr,
		})
	}
}

func (ct *ConstTable) Get(value interface{}) (core.VirtualAddress, bool) {
	addr, ok := ct.constants[value]
	return addr, ok
}

func (ct *ConstTable) All() []ConstEntry {
	return ct.Entries
}
