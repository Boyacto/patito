// internal/semantics/types.go
package semantics

import (
	"fmt"
	"patito/internal/core"
)

type TypeTag = core.TypeTag

const (
	TypeInt    = core.TypeInt
	TypeFloat  = core.TypeFloat
	TypeBool   = core.TypeBool
	TypeString = core.TypeString
	TypeVoid   = core.TypeVoid
)

type SemanticCube map[TypeTag]map[TypeTag]map[string]TypeTag

func NewSemanticCube() SemanticCube {
	cube := make(SemanticCube)

	// int op int
	cube[TypeInt] = map[TypeTag]map[string]TypeTag{
		TypeInt: {
			"+":  TypeInt,
			"-":  TypeInt,
			"*":  TypeInt,
			"/":  TypeInt,
			"==": TypeBool,
			"!=": TypeBool,
			"<":  TypeBool,
			">":  TypeBool,
			"<=": TypeBool,
			">=": TypeBool,
		},
		TypeFloat: {
			"+":  TypeFloat,
			"-":  TypeFloat,
			"*":  TypeFloat,
			"/":  TypeFloat,
			"==": TypeBool,
			"!=": TypeBool,
			"<":  TypeBool,
			">":  TypeBool,
			"<=": TypeBool,
			">=": TypeBool,
		},
	}

	// float op float/int
	cube[TypeFloat] = map[TypeTag]map[string]TypeTag{
		TypeInt: {
			"+":  TypeFloat,
			"-":  TypeFloat,
			"*":  TypeFloat,
			"/":  TypeFloat,
			"==": TypeBool,
			"!=": TypeBool,
			"<":  TypeBool,
			">":  TypeBool,
			"<=": TypeBool,
			">=": TypeBool,
		},
		TypeFloat: {
			"+":  TypeFloat,
			"-":  TypeFloat,
			"*":  TypeFloat,
			"/":  TypeFloat,
			"==": TypeBool,
			"!=": TypeBool,
			"<":  TypeBool,
			">":  TypeBool,
			"<=": TypeBool,
			">=": TypeBool,
		},
	}

	return cube
}

// Lookup returns the result type of an operation between two types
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

// TypeTagToString converts a TypeTag to its string representation
func TypeTagToString(t TypeTag) string {
	switch t {
	case TypeInt:
		return "int"
	case TypeFloat:
		return "float"
	case TypeBool:
		return "bool"
	case TypeString:
		return "string"
	case TypeVoid:
		return "void"
	default:
		return "unknown"
	}
}
