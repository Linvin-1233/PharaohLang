package maat

import (
	"math/big"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"maat/internal/maat/compiler"
)

type instructionKind int

const (
	halt instructionKind = iota
	addOne
	subtractOne
)

type instruction struct {
	kind                  instructionKind
	counter, next, ifZero int
}

func simulate(machine []instruction, initial []int, limit int) ([]int, int) {
	counters := append([]int(nil), initial...)
	state := 0
	for step := 0; step < limit; step++ {
		op := machine[state]
		switch op.kind {
		case halt:
			return counters, step
		case addOne:
			counters[op.counter]++
			state = op.next
		case subtractOne:
			if counters[op.counter] == 0 {
				state = op.ifZero
			} else {
				counters[op.counter]--
				state = op.next
			}
		}
	}
	return nil, limit
}

func translate(machine []instruction, initial []int) string {
	// Each role has its own sign; the state/counter number supplies the rest
	// of the name. These test machines use fewer than 16 states and counters.
	name := func(role rune, index int) string {
		return "𓍹" + string(role) + string(0x13010+rune(index)) + "𓍺"
	}
	state := func(index int) string { return name('𓀀', index) }
	front := func(index int) string { return name('𓀁', index) }
	back := func(index int) string { return name('𓀂', index) }
	var recited strings.Builder
	for i, value := range initial {
		recited.WriteString(front(i) + compiler.FormatNumeral(big.NewInt(int64(value))) + back(i))
	}
	recited.WriteString(state(0))

	reachable := make([]bool, len(machine))
	var visit func(int)
	visit = func(q int) {
		if reachable[q] {
			return
		}
		reachable[q] = true
		op := machine[q]
		if op.kind != halt {
			visit(op.next)
		}
		if op.kind == subtractOne {
			visit(op.ifZero)
		}
	}
	visit(0)
	var verses []string
	for q, op := range machine {
		if !reachable[q] {
			continue
		}
		call := state(q)
		x, xEnd := front(op.counter), back(op.counter)
		switch op.kind {
		case addOne:
			u := name('𓀃', q)
			verses = append(verses,
				stanza(of+x+xEnd, call+u),
				stanza(of+zero, call+x),
				stanza(of+one, u+xEnd+with+state(op.next)))
		case subtractOne:
			d, e := name('𓀄', q), name('𓀅', q)
			verses = append(verses,
				stanza(of+x+xEnd, call+d),
				stanza(of+zero, call+e),
				stanza(of+zero, d+with+e+state(op.ifZero)),
				stanza(of+zero, e+denial+d+x),
				stanza(of+zero, d+denial+e+xEnd+with+state(op.next)))
		case halt:
			// The halt has no machine instruction. These feathers only
			// observe the last value of each counter for comparison.
			var readings []string
			for i := range initial {
				readings = append(readings, call+writing+silence+of+front(i)+back(i))
			}
			verses = append(verses, stanza(of+zero, readings...))
		}
	}
	return poem(recited.String(), verses...)
}

func TestCounterMachines(t *testing.T) {
	check := func(t *testing.T, machine []instruction, initial, want []int) {
		t.Helper()
		lines := strings.Split(strings.TrimSuffix(recite(t, translate(machine, initial), ""), "\n"), "\n")
		if len(lines) != 1 {
			t.Fatalf("machine %+v with %v wrote %q, want one line", machine, initial, lines)
		}
		var got []int
		for _, word := range strings.Fields(lines[0]) {
			n, ok := compiler.ParseNumeral(word)
			if !ok || !n.IsInt64() {
				t.Fatalf("invalid counter output %q", word)
			}
			got = append(got, int(n.Int64()))
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("machine %+v with %v: counters %v, want %v", machine, initial, got, want)
		}
	}
	t.Run("multiplication", func(t *testing.T) {
		machine := []instruction{
			{subtractOne, 0, 1, 6},
			{subtractOne, 1, 2, 4},
			{addOne, 2, 3, 0},
			{addOne, 3, 1, 0},
			{subtractOne, 3, 5, 0},
			{addOne, 1, 4, 0},
			{kind: halt},
		}
		initial := []int{23, 29, 0, 0}
		want, steps := simulate(machine, initial, 10000)
		if steps < 3000 || !reflect.DeepEqual(want, []int{0, 29, 23 * 29, 0}) {
			t.Fatalf("multiplication reference: %v after %d instructions", want, steps)
		}
		check(t, machine, initial, want)
	})
	t.Run("random", func(t *testing.T) {
		rng := rand.New(rand.NewSource(17))
		halted := 0
		for trial := 0; trial < 600; trial++ {
			initial := make([]int, 1+rng.Intn(3))
			for i := range initial {
				initial[i] = rng.Intn(8)
			}
			machine := make([]instruction, 2+rng.Intn(8))
			for i := range machine[:len(machine)-1] {
				machine[i] = instruction{
					kind:    addOne + instructionKind(rng.Intn(2)),
					counter: rng.Intn(len(initial)),
					next:    rng.Intn(len(machine)),
					ifZero:  rng.Intn(len(machine)),
				}
			}
			if want, _ := simulate(machine, initial, 500); want != nil {
				check(t, machine, initial, want)
				halted++
			}
		}
		if halted < 100 {
			t.Fatalf("only %d random machines halted within the budget", halted)
		}
		t.Logf("matched %d random halting machines", halted)
	})
}
