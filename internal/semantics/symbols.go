// internal/semantics/symbols.go
package semantics

import "fmt"

type VarEntry struct {
	Name string
	Type TypeTag
	Addr VirtualAddress
	// Aqui luego podrian ir arrays, etc.
}

type VarTable struct {
	vars map[string]VarEntry
}

func NewVarTable() *VarTable {
	return &VarTable{vars: make(map[string]VarEntry)}
}

func (vt *VarTable) AddVar(name string, t TypeTag, addr VirtualAddress) error {
	if _, ok := vt.vars[name]; ok {
		return fmt.Errorf("variable %q already declared", name)
	}
	vt.vars[name] = VarEntry{Name: name, Type: t, Addr: addr}
	return nil
}

func (vt *VarTable) Get(name string) (VarEntry, bool) {
	v, ok := vt.vars[name]
	return v, ok
}

type FunctionEntry struct {
	Name        string
	Return      TypeTag
	Params      []TypeTag
	ParamsAddrs []VirtualAddress // Guardar los parámetros en la tabla de símbolos
	VarTable    *VarTable
	QuadStart   int
	// NumLocals  map[TypeTag]int
	// NumTemps   map[TypeTag]int
}

type DirFunc struct {
	funcs map[string]*FunctionEntry
}

func NewDirFunc() *DirFunc {
	return &DirFunc{funcs: make(map[string]*FunctionEntry)}
}

func (d *DirFunc) AddFunction(name string, ret TypeTag) (*FunctionEntry, error) {
	if _, ok := d.funcs[name]; ok {
		return nil, fmt.Errorf("function %q already declared", name)
	}
	entry := &FunctionEntry{
		Name:     name,
		Return:   ret,
		VarTable: NewVarTable(),
	}
	d.funcs[name] = entry
	return entry, nil
}

func (d *DirFunc) Get(name string) (*FunctionEntry, bool) {
	fn, ok := d.funcs[name]
	return fn, ok
}
