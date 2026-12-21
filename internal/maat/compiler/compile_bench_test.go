package compiler

import (
	"strings"
	"testing"
)

// Use generated inputs so the compiler can be benchmarked on its own.
func BenchmarkCompiler(b *testing.B) {
	for _, test := range []struct{ name, source string }{
		{"Tape", spell(strings.TrimSuffix(strings.Repeat(spelling[vFlip]+"\n"+spelling[vRight]+"\n", 4096), "\n"))},
		{"Registers", spell(spelling[vNames], strings.Repeat("𓂞𓈖𓀀𓈖𓁚𓊵𓏺\n", 4096)+spelling[vOath])},
		{"Literal", spell(spelling[vNames], "𓂞𓈖𓀀𓈖𓁚𓊵"+strings.Repeat("𓏺", 100000), spelling[vOath])},
	} {
		b.Run(test.name, func(b *testing.B) {
			tokens, err := scan(test.source, nil)
			if err != nil {
				b.Fatal(err)
			}
			b.Run("Scan", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					var scratch tokenBuffer
					if _, err := scan(test.source, scratch[:]); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Parse", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					if _, err := parse(tokens); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Compile", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					if _, err := Compile(test.source); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}
