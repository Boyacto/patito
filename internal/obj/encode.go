// internal/obj/encode.go
package obj

import (
	"encoding/json"
	"os"
)

func Save(filename string, prog *Program) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(prog)
}

func Load(filename string) (*Program, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var prog Program
	dec := json.NewDecoder(f)
	if err := dec.Decode(&prog); err != nil {
		return nil, err
	}
	return &prog, nil
}
