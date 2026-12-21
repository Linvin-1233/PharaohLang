package maat

import (
	"bytes"
	"io"
	"math"
	"strings"
	"testing"

	"maat/internal/maat/compiler"
)

func spell(lines ...string) string {
	verses := []string{"𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦", "𓆓𓂧𓌃𓇋𓈖𓏌𓅱𓀀", "𓇋𓈖𓆓𓁷𓎡𓊹𓉻𓎟𓐙𓂝𓏏𓏭𓁦𓁦"}
	verses = append(verses, lines...)
	return strings.Join(append(verses, "𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽"), "\n")
}

func registerSpell(lines ...string) string {
	verses := append([]string{"𓇋𓅱𓀀𓂋𓐍𓎡𓅱𓇋𓂋𓈖𓎡"}, lines...)
	return spell(append(verses, "𓂜𓈖𓅓𓎛𓀀𓅓𓏏𓐍𓈖𓍝")...)
}

func execute(t *testing.T, source, input string) string {
	t.Helper()
	program, err := Compile(source)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Interpret(program, strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func unary(values ...int) string {
	var out strings.Builder
	for _, value := range values {
		out.WriteString(strings.Repeat("𓏺", value) + "𓂜")
	}
	return out.String()
}

func TestTapeBoundaries(t *testing.T) {
	for edge, step := range map[int64]int64{math.MinInt64: -1, math.MaxInt64: 1} {
		bits := tape{head: edge}
		bits.flip()
		bits.move(step)
		if bits.far == nil || bits.isSet() {
			t.Fatal("position wrapped at", edge)
		}
		bits.flip()
		bits.move(step)
		if bits.isSet() {
			t.Fatal("distant positions alias")
		}
		bits.move(-step)
		if !bits.isSet() {
			t.Fatal("lost distant cell")
		}
		bits.flip()
		bits.move(-step)
		if bits.far != nil || bits.head != edge || !bits.isSet() {
			t.Fatal("lost boundary cell")
		}
	}
}

func TestDeepLoops(t *testing.T) {
	const depth = 12000
	source := spell("𓂜𓋴𓌳𓄿𓀀", strings.Repeat("𓂜𓋴𓎛𓈎𓂋𓀀\n", depth)+"𓂜𓋴𓌳𓄿𓀀"+strings.Repeat("\n𓂜𓋴𓅓𓂋𓀀", depth), "𓂜𓋴𓂋𓅓𓁿𓀀")
	if got := execute(t, source, ""); got != "𓂜" {
		t.Fatal(got)
	}
}

func TestProcessionDirection(t *testing.T) {
	source := registerSpell("𓏎𓈖𓀀𓈖𓁠𓏐𓏺𓏺𓏺𓈖𓁟𓏐𓏺𓈖𓁚𓂜𓏐",
		"𓅓𓁠𓂋𓁚", "𓊹𓊹𓇍𓂻𓂋𓍝", "𓂞𓈖𓀀𓈖𓄖𓊵𓈖𓄂", "𓊵𓊹𓏥𓅓𓋴𓏏𓋴𓈖",
		"𓅓𓁚𓂋𓁠", "𓊹𓊹𓇍𓂻𓂋𓍝", "𓆓𓂧𓀀𓎛𓋴𓃀𓊵𓈖𓄖", "𓊵𓊹𓏥𓅓𓋴𓏏𓋴𓈖")
	if got := execute(t, source, ""); got != "𓏺𓏺𓏺𓏺𓂜𓏺𓏺𓏺𓂜" {
		t.Fatal(got)
	}
}

func TestCountdown(t *testing.T) {
	const take = "𓈖𓎛𓅓𓈖𓀀𓊵𓅓𓂝𓁚"
	const copyCounter = "𓂞𓈖𓀀𓈖𓁟𓊵𓈖𓁚"
	for _, tc := range []struct{ first, second, input, want string }{
		{take, copyCounter, "4", "6"},
		{copyCounter, take, "4", "10"},
		{"𓂞𓈖𓀀𓈖𓁟𓊵𓏺𓏺", take, "100000", "200000"},
	} {
		source := registerSpell("𓋴𓆓𓅓𓀀𓎛𓋴𓃀𓈖𓁚", "𓅱𓎛𓅓𓀀𓌃𓈖𓁚", tc.first, tc.second, "𓊵𓈖𓁚", "𓏞𓁟𓎛𓋴𓃀𓈖𓁟")
		if got := execute(t, source, tc.input); got != tc.want+"\n" {
			t.Fatal(got)
		}
	}
}

func TestLargeInputAndPartialOutput(t *testing.T) {
	source := registerSpell("𓋴𓆓𓅓𓀀𓎛𓋴𓃀𓈖𓁚", "𓂞𓈖𓀀𓈖𓁚𓊵𓈖𓁚", "𓏞𓁟𓎛𓋴𓃀𓈖𓁚", "𓂜𓅱𓂧𓈖𓄣𓈖𓁚𓂋𓄣𓈖𓁟")
	program, err := Compile(source)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	input := strings.Repeat("0", 140000) + "18446744073709551617"
	err = Interpret(program, strings.NewReader(input), &output)
	if err == nil || !strings.HasPrefix(err.Error(), "8:1 Broken oath") || output.String() != "36893488147419103234\n" {
		t.Fatalf("output %q, error %v", output.String(), err)
	}
}

func BenchmarkInterpret(b *testing.B) {
	run := func(name string, program Program, input string) {
		b.Run(name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if err := Interpret(program, strings.NewReader(input), io.Discard); err != nil {
					b.Fatal(err)
				}
			}
		})
	}

	run("Transfer", Program{
		{Op: compiler.Add, Target: 1, Amount: 10000},
		{Op: compiler.WhilePositive, Target: 1, Body: Program{
			{Op: compiler.Add, Target: 2, Amount: 1},
			{Op: compiler.Decrement, Target: 1},
		}},
		{Op: compiler.WriteInteger, Target: 2},
	}, "")
	run("Unary", Program{{Op: compiler.Add, Target: 1, Amount: 100000}, {Op: compiler.PrintUnary, Target: 1}}, "")
}
