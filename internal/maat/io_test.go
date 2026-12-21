package maat

import (
	"bufio"
	"errors"
	"io"
	"math/big"
	"strings"
	"testing"
	"testing/iotest"

	"maat/internal/maat/compiler"
)

func TestDecimalGroupsAndRefills(t *testing.T) {
	fields := []string{"0", "00001", "18446744073709551615", "18446744073709551616"}
	for _, length := range []int{17, 18, 19, 20, 35, 36, 37, 53, 54, 55, 127} {
		fields = append(fields, strings.Repeat("9", length), "1"+strings.Repeat("0", length))
	}
	data := "\t" + strings.Join(fields, " \t\n\v\f\r")
	for _, src := range []io.Reader{
		strings.NewReader(data),
		iotest.OneByteReader(strings.NewReader(data)),
		iotest.DataErrReader(strings.NewReader(data)),
	} {
		in := numberReader{reader: bufio.NewReaderSize(src, 19)}
		var got big.Int
		for _, field := range fields {
			want, _ := new(big.Int).SetString(field, 10)
			if err := in.readNumber(&got, 7); err != nil || got.Cmp(want) != 0 {
				t.Fatalf("field %s: got %s, error %v", field, &got, err)
			}
		}
		if err := in.readNumber(&got, 8); err == nil || err.Error() != "8:1 Missing input integer" {
			t.Fatalf("missing field: %v", err)
		}
	}
}

func TestInputErrorsOnDemand(t *testing.T) {
	read := compiler.Statement{Op: compiler.ReadInteger, Target: 1}
	program := Program{read, {Op: compiler.WriteInteger, Target: 1}, read}
	for _, invalid := range []string{"-1", "+2", "2\x00", "3\xff", strings.Repeat("9", 55) + "x"} {
		var out strings.Builder
		err := Interpret(program, strings.NewReader("42 "+invalid), &out)
		if out.String() != "42\n" || err == nil || err.Error() != "Expected a nonnegative decimal integer on stdin" {
			t.Fatalf("input %q: output %q, error %v", invalid, out.String(), err)
		}
	}
	input := io.MultiReader(strings.NewReader("1 2"), iotest.ErrReader(io.ErrUnexpectedEOF))
	if err := Interpret(program, input, io.Discard); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("lost read error: %v", err)
	}
}

func TestInputIsolation(t *testing.T) {
	program := Program{{Op: compiler.ReadInteger, Target: 1}, {Op: compiler.WriteInteger, Target: 1}}
	for i := 1; i <= 16; i++ {
		value := strings.Repeat("1234567890", i)
		t.Run(value[:i], func(t *testing.T) {
			t.Parallel()
			for j := 0; j < 5; j++ {
				var out strings.Builder
				err := Interpret(program, strings.NewReader(value+" unread"), &out)
				if err != nil || out.String() != value+"\n" {
					t.Fatalf("output %q, error %v", out.String(), err)
				}
			}
		})
	}
}

func TestDecimalOutputBoundaries(t *testing.T) {
	fields := []string{"18446744073709551615", "18446744073709551616", strings.Repeat("1234567890", 1000), "0"}
	var program Program
	for range fields {
		program = append(program, compiler.Statement{Op: compiler.ReadInteger, Target: 1}, compiler.Statement{Op: compiler.WriteInteger, Target: 1})
	}
	var dst strings.Builder
	out := bufio.NewWriterSize(&dst, minOutputSize)
	prefix := strings.Repeat("x", out.Size()-20)
	out.WriteString(prefix)
	if err := Interpret(program, strings.NewReader(strings.Join(fields, " ")), out); err != nil {
		t.Fatal(err)
	}
	if dst.String() != prefix+strings.Join(fields, "\n")+"\n" {
		t.Fatal("decimal output changed across a flush")
	}
}
