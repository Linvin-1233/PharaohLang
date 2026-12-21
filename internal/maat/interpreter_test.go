package maat

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"maat/internal/maat/compiler"
)

func TestLocalAndSparseTape(t *testing.T) {
	var bits tape
	// Set cells on both sides of each 64-bit word and both sparse boundaries.
	for i := 0; i < localRadius+64; i++ {
		bits.move(-1)
	}
	start := bits.head
	for pos := start; pos <= -start; pos++ {
		if bits.isSet() {
			t.Fatalf("unexpected alias at %d", pos)
		}
		if pos%64 == 0 || (pos+1)%64 == 0 {
			bits.flip()
		}
		bits.move(1)
	}
	for pos := -start; pos >= start; pos-- {
		bits.move(-1)
		want := pos%64 == 0 || (pos+1)%64 == 0
		if bits.isSet() != want {
			t.Fatalf("cell %d: want %v", pos, want)
		}
		if want {
			bits.flip()
		}
		if bits.isSet() {
			t.Fatalf("failed to clear cell %d", pos)
		}
	}
	if len(bits.ones) != 0 {
		t.Fatal("empty sparse cells retained")
	}
}

func TestUnaryBatchesPreserveRegister(t *testing.T) {
	for _, n := range []int{0, 1, batchSize - 1, batchSize, batchSize + 1, 3*batchSize + 1} {
		program := Program{
			{Op: compiler.Add, Target: 1, Amount: int64(n)},
			{Op: compiler.PrintUnary, Target: 1},
			{Op: compiler.WriteInteger, Target: 1},
		}
		var out bytes.Buffer
		if err := Interpret(program, nil, &out); err != nil {
			t.Fatal(err)
		}
		if out.String() != strings.Repeat("𓏺", n)+fmt.Sprintf("𓂜%d\n", n) {
			t.Fatalf("incorrect output or changed register at count %d", n)
		}
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestOutputIsolation(t *testing.T) {
	program := Program{{Op: compiler.Flip}, {Op: compiler.Emit}}
	if err := Interpret(program, nil, failedWriter{}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("flush error lost: %v", err)
	}
	var dst bytes.Buffer
	out := bufio.NewWriter(&dst)
	if err := Interpret(program, nil, out); err != nil {
		t.Fatal(err)
	}
	if dst.String() != "𓏺" {
		t.Fatal("caller buffer was not flushed")
	}
	for i := 0; i < 16; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			var own bytes.Buffer
			if err := Interpret(program, nil, &own); err != nil || own.String() != "𓏺" {
				t.Fatalf("output %q, error %v", own.String(), err)
			}
		})
	}
}
