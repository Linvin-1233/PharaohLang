package examples

import (
	"bytes"
	"fmt"
	"math/rand"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"maat/internal/maat"
	"maat/internal/maat/compiler"
)

func TestExamplePoems(t *testing.T) {
	for _, example := range []struct {
		file string
		test func(*testing.T, func(...int) string)
	}{
		{"basics/𓂀", func(t *testing.T, run func(...int) string) {
			if got := run(); got != "𓋹𓍑𓋴\n" {
				t.Fatalf("blessing = %q", got)
			}
		}},
		{"fibonacci/𓇳", func(t *testing.T, run func(...int) string) {
			check(t, run(), nil, []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34}, separate)
		}},
		{"two-birds/𓅣𓅞", func(t *testing.T, run func(...int) string) {
			lines := strings.Split(run(), "\n")
			if len(lines) != 31 || lines[30] != "" {
				t.Fatalf("expected thirty lines with final LF, got %q", lines)
			}
			for i, line := range lines[:30] {
				n := i + 1
				var signs string
				if n%3 == 0 {
					signs += "𓅣"
				}
				if n%5 == 0 {
					signs += "𓅞"
				}
				if signs != "" {
					if line != signs {
						t.Fatalf("sunrise %d: got %q, want %q", n, line, signs)
					}
				} else {
					check(t, line+"\n", []int{n}, []int{n}, separate)
				}
			}
		}},
		{"two-birds/𓊡", func(t *testing.T, run func(...int) string) {
			for a := 1; a <= 12; a++ {
				for b := 1; b <= 12; b++ {
					n := 1
					for n%a != 0 || n%b != 0 {
						n++
					}
					check(t, run(a, b), []int{a, b}, []int{n}, separate)
				}
			}
		}},
		{"primes/𓈗", func(t *testing.T, run func(...int) string) {
			for bound := 0; bound <= 60; bound++ {
				var want []int
				for n := 2; n <= bound; n++ {
					divisors := 0
					for d := 1; d <= n; d++ {
						if n%d == 0 {
							divisors++
						}
					}
					if divisors == 2 {
						want = append(want, n)
					}
				}
				check(t, run(bound), []int{bound}, want, separate)
			}
		}},
		{"temple-offerings/𓊵", func(t *testing.T, run func(...int) string) {
			rng := rand.New(rand.NewSource(9))
			for trial := 0; trial < 100; trial++ {
				values := make([]int, trial%11)
				for i := range values {
					values[i] = rng.Intn(32)
				}
				best := 0
				for subset := 0; subset < 1<<len(values); subset++ {
					if subset&(subset>>1) != 0 {
						continue
					}
					sum := 0
					for i, value := range values {
						if subset&(1<<i) != 0 {
							sum += value
						}
					}
					best = max(best, sum)
				}
				input := append([]int{len(values)}, values...)
				check(t, run(input...), input, []int{best}, separate)
			}
		}},
		{"sorting/𓍝", func(t *testing.T, run func(...int) string) {
			rng := rand.New(rand.NewSource(10))
			for trial := 0; trial < 150; trial++ {
				values := make([]int, trial%7)
				for i := range values {
					values[i] = rng.Intn(8)
				}
				var want []int
				for n := 0; n <= 7; n++ {
					for _, value := range values {
						if value == n {
							want = append(want, n)
						}
					}
				}
				check(t, run(values...), values, want, groupEqual)
			}
		}},
	} {
		t.Run(example.file, func(t *testing.T) {
			program, err := maat.CompileFile("𓉐/" + example.file + ".maat")
			if err != nil {
				t.Fatal(err)
			}
			example.test(t, func(values ...int) string {
				t.Helper()
				var input strings.Builder
				for _, n := range values {
					fmt.Fprintln(&input, strconv.Itoa(n))
				}
				var output bytes.Buffer
				if err := maat.Interpret(program, strings.NewReader(input.String()), &output); err != nil {
					t.Fatal(err)
				}
				return output.String()
			})
		})
	}
}

type lineBreaks bool

const (
	separate   lineBreaks = false
	groupEqual lineBreaks = true
)

func check(t *testing.T, output string, input, want []int, group lineBreaks) {
	t.Helper()
	var got []int
	for _, word := range strings.Fields(output) {
		n, ok := compiler.ParseNumeral(word)
		if !ok || !n.IsInt64() {
			t.Fatalf("input %v: invalid numeral %q", input, word)
		}
		got = append(got, int(n.Int64()))
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("input %v: got %v, want %v", input, got, want)
	}
	var gaps strings.Builder
	for i, n := range want {
		if group && i+1 < len(want) && n == want[i+1] {
			gaps.WriteByte(' ')
		} else {
			gaps.WriteByte('\n')
		}
	}
	var actualGaps strings.Builder
	for _, r := range output {
		if r == ' ' || r == '\n' {
			actualGaps.WriteRune(r)
		}
	}
	if actualGaps.String() != gaps.String() {
		t.Fatalf("input %v: unexpected grouping or final LF in %q", input, output)
	}
}
