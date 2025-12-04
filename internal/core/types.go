// internal/core/types.go
package core

type TypeTag int

const (
	TypeInt TypeTag = iota
	TypeFloat
	TypeBool
	TypeString
	TypeVoid
)
