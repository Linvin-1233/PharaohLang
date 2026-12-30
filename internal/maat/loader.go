package maat

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"maat/internal/maat/compiler"
)

type Program = *compiler.Program

func Compile(source string) (Program, error) {
	return compiler.Compile(source)
}

func CompileFile(path string) (Program, error) {
	name, ok := strings.CutSuffix(filepath.Base(path), ".maat")
	if !ok || !compiler.ValidName(name) {
		return nil, fmt.Errorf("Expected a hieroglyphic file name with the .maat extension")
	}
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Compile(string(source))
}
