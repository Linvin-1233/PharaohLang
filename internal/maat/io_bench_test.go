package maat

import (
	"bytes"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"maat/internal/maat/compiler"
)

func BenchmarkIO(b *testing.B) {
	b.Run("Small", func(b *testing.B) {
		values := make([]string, 200000)
		for i := range values {
			values[i] = strconv.Itoa(i % 10000)
		}
		benchmarkInput(b, strings.Join(values, " "), len(values))
	})
	b.Run("Large", func(b *testing.B) {
		benchmarkInput(b, strings.TrimSpace(strings.Repeat("18446744073709551617 ", 50000)), 50000)
	})
	b.Run("Strokes", func(b *testing.B) {
		benchmarkOutput(b, compiler.Statement{Op: compiler.PrintUnary, Target: 1}, strings.Repeat("𓏺", 100000)+"𓂜")
	})
	b.Run("Lines", func(b *testing.B) {
		var want strings.Builder
		for n := 100000; n > 0; n-- {
			want.WriteString(strconv.Itoa(n))
			want.WriteByte('\n')
		}
		benchmarkOutput(b, compiler.Statement{Op: compiler.WhilePositive, Target: 1, Body: Program{
			{Op: compiler.WriteInteger, Target: 1}, {Op: compiler.Decrement, Target: 1},
		}}, want.String())
	})
}

func benchmarkInput(b *testing.B, data string, count int) {
	path := filepath.Join(b.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f, err := os.Open(path)
		if err != nil {
			b.Fatal(err)
		}
		in := newNumberReader(f)
		var n big.Int
		for j := 0; j < count; j++ {
			if err := in.readNumber(&n, 1); err != nil {
				f.Close()
				b.Fatal(err)
			}
		}
		in.release()
		if err := f.Close(); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkOutput(b *testing.B, body compiler.Statement, expected string) {
	program := Program{{Op: compiler.ReadInteger, Target: 1}, body}
	want := []byte(expected)
	var out bytes.Buffer
	out.Grow(len(want))
	b.SetBytes(int64(len(want)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out.Reset()
		if err := Interpret(program, strings.NewReader("100000\n"), &out); err != nil {
			b.Fatal(err)
		}
		if !bytes.Equal(out.Bytes(), want) {
			b.Fatal("incorrect output")
		}
	}
}
