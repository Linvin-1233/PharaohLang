package maat

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Prepare sources outside the measured loops.
func compileInputs(b *testing.B) map[string][]string {
	files, err := filepath.Glob("../../examples/*.maat")
	if err != nil || len(files) == 0 {
		b.Fatal("cannot load example files", err)
	}
	var examples []string
	sources := make(map[string]string)
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			b.Fatal(err)
		}
		examples = append(examples, string(data))
		sources[filepath.Base(file)] = string(data)
	}
	repeat := func(file string, copies int) string {
		lines := strings.Split(strings.ReplaceAll(strings.TrimRight(sources[file], "\r\n"), "\r\n", "\n"), "\n")
		start, end := 3, spelling[vPure]
		if lines[3] == spelling[vNames] {
			start, end = 4, spelling[vOath]
		}
		i := slices.Index(lines, end)
		if i < start {
			b.Fatalf("missing body in %s", file)
		}
		return strings.Join(lines[:start], "\n") + "\n" +
			strings.Repeat(strings.Join(lines[start:i], "\n")+"\n", copies) + strings.Join(lines[i:], "\n")
	}
	return map[string][]string{
		"Examples":  examples,
		"Tape":      {repeat("𓈗.maat", 64)},
		"Registers": {repeat("𓍝.maat", 600)},
		"Literal":   {spell(spelling[vNames], "𓂞𓈖𓀀𓈖𓁚𓊵"+strings.Repeat("𓏺", 100000), spelling[vOath])},
	}
}

func BenchmarkCompiler(b *testing.B) {
	inputs := compileInputs(b)
	for _, name := range []string{"Examples", "Tape", "Registers", "Literal"} {
		sources := inputs[name]
		b.Run(name, func(b *testing.B) {
			var tokens [][]token
			for _, source := range sources {
				t, err := scan(source, nil)
				if err != nil {
					b.Fatal(err)
				}
				tokens = append(tokens, t)
			}
			b.Run("Scan", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					for _, s := range sources {
						var scratch tokenBuffer
						if _, err := scan(s, scratch[:]); err != nil {
							b.Fatal(err)
						}
					}
				}
			})
			b.Run("Parse", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					for _, ts := range tokens {
						if _, err := parse(ts); err != nil {
							b.Fatal(err)
						}
					}
				}
			})
			b.Run("Compile", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					for _, s := range sources {
						if _, err := Compile(s); err != nil {
							b.Fatal(err)
						}
					}
				}
			})
		})
	}
}
