package maat

import (
	"io"
	"os"
	"strings"
	"testing"
)

func BenchmarkCompile(b *testing.B) {
	for _, path := range []string{"fibonacci/𓇳", "primes/𓈗", "temple-offerings/𓊵"} {
		source, err := os.ReadFile("../../examples/𓉐/" + path + ".maat")
		if err != nil {
			b.Fatal(err)
		}
		benchmarkSource := string(source)
		name, _, _ := strings.Cut(path, "/")
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(source)))
			for i := 0; i < b.N; i++ {
				if _, err := Compile(benchmarkSource); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkInterpret(bench *testing.B) {
	for _, tc := range []struct {
		name, path, input string
	}{
		{"fibonacci", "fibonacci/𓇳", ""},
		{"primes-up-to-30", "primes/𓈗", "30"},
		{"six-temple-offerings", "temple-offerings/𓊵", "6 5 1 4 2 0 2"},
		{"six-way-sort", "sorting/𓍝", "5 1 4 2 0 2"},
	} {
		program, err := CompileFile("../../examples/𓉐/" + tc.path + ".maat")
		if err != nil {
			bench.Fatal(err)
		}
		bench.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if err := Interpret(program, strings.NewReader(tc.input), io.Discard); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	program, err := Compile(poem(a+strings.Repeat("𓁨", 5)+b,
		stanza(of+a+b, b+writing+silence)))
	if err != nil {
		bench.Fatal(err)
	}
	bench.Run("skip-10^30-breaths", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if err := Interpret(program, strings.NewReader(""), io.Discard); err != nil {
				b.Fatal(err)
			}
		}
	})
}
