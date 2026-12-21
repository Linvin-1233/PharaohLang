package maat

import (
	"bytes"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

func spell(lines ...string) string {
	verses := []string{spelling[vTitle], spelling[vSpeaker], spelling[vHail]}
	verses = append(verses, lines...)
	return strings.Join(append(verses, spelling[vFourfold]), "\n")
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

func TestExamples(t *testing.T) {
	sorted := unary(0, 1, 2, 2, 4, 5)
	fib := unary(0, 1, 1, 2, 3, 5, 8, 13, 21, 34)
	for file, want := range map[string]string{
		"𓂀": "𓏺", "𓍯": "𓏺𓏺𓂜", "𓃀𓏏": "𓏺𓏺𓂜𓂜",
		"𓈗": sorted, "𓍝": sorted, "𓍝𓆄": sorted,
		"𓆣": fib, "𓆣𓁟": fib,
		"𓊵": "11\n",
	} {
		data, err := os.ReadFile("../../examples/" + file + ".maat")
		if err != nil {
			t.Fatal(err)
		}
		if got := execute(t, string(data), "6\r\n5 1 4 2 0 2"); got != want {
			t.Errorf("%s: got %q, want %q", file, got, want)
		}
	}
}

func TestSinglePass(t *testing.T) {
	data, err := os.ReadFile("../../examples/𓍝𓆄.maat")
	if err != nil {
		t.Fatal(err)
	}
	source := strings.ReplaceAll(string(data), "\r\n", "\n")
	source = strings.Replace(source, spelling[vAgain]+"\n", "", 1)
	if got := execute(t, source, ""); got != unary(1, 4, 2, 0, 2, 5) {
		t.Fatalf("unexpected single pass output %q", got)
	}
}

func TestTempleOfferings(t *testing.T) {
	data, err := os.ReadFile("../../examples/𓊵.maat")
	if err != nil {
		t.Fatal(err)
	}
	program, err := Compile(string(data))
	if err != nil {
		t.Fatal(err)
	}
	// Compare every sequence of up to seven altars against all nonadjacent selections.
	var check func([]int)
	check = func(values []int) {
		best := 0
		for mask := 0; mask < 1<<len(values); mask++ {
			if mask&(mask>>1) != 0 {
				continue
			}
			total := 0
			for i, value := range values {
				if mask&(1<<i) != 0 {
					total += value
				}
			}
			best = max(best, total)
		}
		input := strconv.Itoa(len(values))
		for _, value := range values {
			input += " " + strconv.Itoa(value)
		}
		var out strings.Builder
		if err := Interpret(program, strings.NewReader(input), &out); err != nil || out.String() != strconv.Itoa(best)+"\n" {
			t.Fatalf("input %q: got %q, error %v, want %d", input, out.String(), err, best)
		}
		if len(values) < 7 {
			for value := range 3 {
				check(append(values, value))
			}
		}
	}
	check(nil)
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

func TestInvalidSource(t *testing.T) {
	for source, want := range map[string]string{
		spell("𓂀𓂀\U0001F600"):  "4:3 Only hieroglyphs are allowed, found U+1F600",
		spell(""):              "4:1 Empty verse",
		spell("𓂀"):             "4:1 Unknown verse",
		spell(spelling[vOpen]): "4:1 Unclosed denial",
		spell(spelling[vNames], "𓏎𓈖𓀀𓈖𓁚𓂜𓏐𓈖𓁚𓏐𓏺"):                          "5:1 Duplicate deity",
		spell(spelling[vNames], "𓅱𓎛𓅓𓀀𓌃𓈖𓁚", "𓊵𓈖𓁟"):                       "6:1 Expected blessing for 𓁚 from line 5",
		spell(spelling[vNames], "𓏎𓈖𓀀𓈖𓁟𓂜𓏐", "𓅓𓁟𓂋𓁟", spelling[vApproach]): "8:1 Expected a paired action",
	} {
		if _, err := Compile(source); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("got %v, want %s", err, want)
		}
	}
}

func TestDeepLoops(t *testing.T) {
	const depth = 12000
	source := spell(spelling[vFlip], strings.Repeat(spelling[vOpen]+"\n", depth)+spelling[vFlip]+strings.Repeat("\n"+spelling[vClose], depth), spelling[vEmit])
	if got := execute(t, source, ""); got != "𓂜" {
		t.Fatal(got)
	}
}

func TestProcessionDirection(t *testing.T) {
	source := spell(spelling[vNames], "𓏎𓈖𓀀𓈖𓁠𓏐𓏺𓏺𓏺𓈖𓁟𓏐𓏺𓈖𓁚𓂜𓏐",
		"𓅓𓁠𓂋𓁚", spelling[vApproach], spelling[vAddToRear], spelling[vRest],
		"𓅓𓁚𓂋𓁠", spelling[vApproach], spelling[vSpeakRear], spelling[vRest], spelling[vOath])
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
		source := spell(spelling[vNames], "𓋴𓆓𓅓𓀀𓎛𓋴𓃀𓈖𓁚", "𓅱𓎛𓅓𓀀𓌃𓈖𓁚", tc.first, tc.second, "𓊵𓈖𓁚", "𓏞𓁟𓎛𓋴𓃀𓈖𓁟", spelling[vOath])
		if got := execute(t, source, tc.input); got != tc.want+"\n" {
			t.Fatal(got)
		}
	}
}

func TestLargeInputAndPartialOutput(t *testing.T) {
	source := spell(spelling[vNames], "𓋴𓆓𓅓𓀀𓎛𓋴𓃀𓈖𓁚", "𓂞𓈖𓀀𓈖𓁚𓊵𓈖𓁚", "𓏞𓁟𓎛𓋴𓃀𓈖𓁚", "𓂜𓅱𓂧𓈖𓄣𓈖𓁚𓂋𓄣𓈖𓁟", spelling[vOath])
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

	var values strings.Builder
	values.WriteString("10000\n")
	for i := 0; i < 10000; i++ {
		values.WriteString(strconv.Itoa(i%17) + " ")
	}
	for _, file := range []string{"𓈗", "𓍝", "𓍝𓆄", "𓊵"} {
		data, err := os.ReadFile("../../examples/" + file + ".maat")
		if err != nil {
			b.Fatal(err)
		}
		program, err := Compile(string(data))
		if err != nil {
			b.Fatal(err)
		}
		input := ""
		if file == "𓊵" {
			input = values.String()
		}
		run(file, program, input)
	}
	run("Transfer", Program{
		{op: add, target: 1, amount: 10000},
		{op: whilePositive, target: 1, body: Program{
			{op: add, target: 2, amount: 1},
			{op: decrement, target: 1},
		}},
		{op: writeInteger, target: 2},
	}, "")
	run("Unary", Program{{op: add, target: 1, amount: 100000}, {op: printUnary, target: 1}}, "")
}
