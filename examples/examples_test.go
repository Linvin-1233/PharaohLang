package examples_test

import (
	"bytes"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"maat/internal/maat"
	"maat/internal/maat/compiler"
)

func execute(t *testing.T, source, input string) string {
	t.Helper()
	program, err := maat.Compile(source)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := maat.Interpret(program, strings.NewReader(input), &out); err != nil {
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

const exampleRoot = "𓉐/"

func exampleFiles(t testing.TB) []string {
	t.Helper()
	files, err := filepath.Glob(exampleRoot + "*/*.maat")
	if err != nil || len(files) == 0 {
		t.Fatal("cannot load example files", err)
	}
	return files
}

func TestExampleSuites(t *testing.T) {
	for _, file := range exampleFiles(t) {
		program, err := maat.CompileFile(file)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if program[0].Op != compiler.TestSubject {
			continue
		}
		t.Run(filepath.Base(file), func(t *testing.T) {
			var report strings.Builder
			err := maat.Interpret(program, nil, &report)
			t.Log(report.String())
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func readExample(t testing.TB, name string) string {
	t.Helper()
	data, err := os.ReadFile(exampleRoot + name + ".maat")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestExamples(t *testing.T) {
	sorted := unary(0, 1, 2, 2, 4, 5)
	fib := unary(0, 1, 1, 2, 3, 5, 8, 13, 21, 34)
	for file, want := range map[string]string{
		"basics/𓂀":           "𓏺",
		"loops/𓍯":            "𓏺𓏺𓂜",
		"loops/𓃀𓏏":           "𓏺𓏺𓂜𓂜",
		"bubble-sort/𓈗":      sorted,
		"bubble-sort/𓍝":      sorted,
		"bubble-sort/𓍝𓆄":     sorted,
		"fibonacci/𓆣":        fib,
		"fibonacci/𓆣𓁟":       fib,
		"temple-offerings/𓊵": "11\n",
	} {
		if got := execute(t, readExample(t, file), "6\r\n5 1 4 2 0 2"); got != want {
			t.Errorf("%s: got %q, want %q", file, got, want)
		}
	}
}

func TestSinglePass(t *testing.T) {
	source := strings.ReplaceAll(readExample(t, "bubble-sort/𓍝𓆄"), "\r\n", "\n")
	source = strings.Replace(source, "𓇋𓂋𓈙𓃀𓊵𓅱𓎛𓅓𓌃\n", "", 1)
	if got := execute(t, source, ""); got != unary(1, 4, 2, 0, 2, 5) {
		t.Fatalf("unexpected single pass output %q", got)
	}
}

func TestTempleOfferings(t *testing.T) {
	program, err := maat.Compile(readExample(t, "temple-offerings/𓊵"))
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
		if err := maat.Interpret(program, strings.NewReader(input), &out); err != nil || out.String() != strconv.Itoa(best)+"\n" {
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

func TestFileCalls(t *testing.T) {
	program, err := maat.CompileFile(exampleRoot + "modules/𓂀𓏽.maat")
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	if err := maat.Interpret(program, strings.NewReader("6"), &output); err != nil || output.String() != "24\n" {
		t.Fatalf("nested calls: %q, %v", output.String(), err)
	}
}

func BenchmarkCompileExamples(b *testing.B) {
	var sources []string
	for _, file := range exampleFiles(b) {
		data, err := os.ReadFile(file)
		if err != nil {
			b.Fatal(err)
		}
		sources = append(sources, string(data))
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, source := range sources {
			if _, err := maat.Compile(source); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func BenchmarkInterpret(b *testing.B) {
	run := func(name string, program maat.Program, input string) {
		b.Run(name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if err := maat.Interpret(program, strings.NewReader(input), io.Discard); err != nil {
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
	for _, file := range []string{"bubble-sort/𓈗", "bubble-sort/𓍝", "bubble-sort/𓍝𓆄", "temple-offerings/𓊵"} {
		program, err := maat.Compile(readExample(b, file))
		if err != nil {
			b.Fatal(err)
		}
		input := ""
		if file == "temple-offerings/𓊵" {
			input = values.String()
		}
		run(path.Base(file), program, input)
	}
}

func BenchmarkSortOutput(b *testing.B) {
	var want string
	for _, v := range []int{0, 1, 2, 2, 4, 5} {
		want += strings.Repeat("𓏺", v) + "𓂜"
	}
	for _, file := range []string{"𓈗", "𓍝", "𓍝𓆄"} {
		program, err := maat.Compile(readExample(b, "bubble-sort/"+file))
		if err != nil {
			b.Fatal(err)
		}
		b.Run(file, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				var out strings.Builder
				if err := maat.Interpret(program, nil, &out); err != nil || out.String() != want {
					b.Fatalf("bad output %q, err %v", out.String(), err)
				}
			}
		})
	}
}
