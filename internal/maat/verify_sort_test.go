package maat

import (
	"os"
	"strings"
	"testing"
)

func BenchmarkSortOutput(b *testing.B) {
	var want string
	for _, v := range []int{0, 1, 2, 2, 4, 5} {
		want += strings.Repeat("𓏺", v) + "𓂜"
	}
	for _, file := range []string{"𓈗", "𓍝", "𓍝𓆄"} {
		data, err := os.ReadFile("../../examples/" + file + ".maat")
		if err != nil {
			b.Fatal(err)
		}
		program, err := Compile(string(data))
		if err != nil {
			b.Fatal(err)
		}
		b.Run(file, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				var out strings.Builder
				if err := Interpret(program, nil, &out); err != nil || out.String() != want {
					b.Fatalf("bad output %q, err %v", out.String(), err)
				}
			}
		})
	}
}
