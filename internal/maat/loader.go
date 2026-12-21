package maat

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"maat/internal/maat/compiler"
)

// Program is the syntax tree consumed by the interpreter.
type Program = compiler.Program

// Compile is the single-source entry point. Use CompileFile for references.
func Compile(source string) (Program, error) {
	return compiler.Compile(source)
}

func readProgram(path string) (Program, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Compile(string(source))
}

// Each compilation owns its cache. A nil entry is on the current load path.
type modules map[string]Program

// CompileFile links sibling files before execution, including calls inside
// branches that may never run. No source text is spliced into another file.
func CompileFile(path string) (Program, error) {
	name, ok := strings.CutSuffix(filepath.Base(path), ".maat")
	if !ok || !compiler.ValidName(name) {
		return nil, fmt.Errorf("Expected a hieroglyphic file name with the .maat extension")
	}
	return make(modules).load(filepath.Clean(path), nil)
}

func (files modules) load(path string, ref *compiler.Statement) (Program, error) {
	program, seen := files[path]
	if seen && program == nil {
		return nil, fmt.Errorf("Circular reference to %s", filepath.Base(path))
	}
	if !seen {
		var err error
		program, err = readProgram(path)
		if err != nil {
			return nil, err
		}
	}
	body := program
	if ref != nil {
		first := program[0]
		switch {
		case first.Op == compiler.TestSubject:
			return nil, fmt.Errorf("Cannot reference a test suite")
		case ref.Op != compiler.TestSubject && first.Op == compiler.ServeTCP:
			return nil, fmt.Errorf("Cannot call a service as a subprogram")
		case ref.Op == compiler.TestSubject && ref.Amount != 0:
			if first.Op != compiler.ServeTCP || first.Amount != ref.Amount {
				return nil, fmt.Errorf("Expected a service on port %d", ref.Amount)
			}
		case first.Op == compiler.ServeTCP:
			body = program[1:] // Offline cases need only the handler.
		}
	}
	if !seen {
		files[path] = nil
		if err := files.link(filepath.Dir(path), body); err != nil {
			return nil, err
		}
		files[path] = program
	}
	return body, nil
}

// Walk blocks iteratively, so block depth does not consume the Go call stack.
func (files modules) link(dir string, body Program) error {
	pending := []Program{body}
	for len(pending) > 0 {
		block := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		for i := range block {
			s := &block[i]
			switch s.Op {
			case compiler.Call, compiler.ServeTCP, compiler.TestSubject:
				// The lexer accepts only a hieroglyphic stem, never a path.
				name := s.Text + ".maat"
				target, err := files.load(filepath.Join(dir, name), s)
				if err != nil {
					return fmt.Errorf("%d:1 Cannot load %s: %w", s.Line, name, err)
				}
				s.Body = target
			default:
				if len(s.Body) > 0 {
					pending = append(pending, s.Body)
				}
			}
		}
	}
	return nil
}
