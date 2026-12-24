package maat

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"strings"
	"testing"
	"time"
)

const (
	opening  = "𓄂𓏏𓂝𓅓"
	likeness = "𓏇𓇋𓎼𓂋𓀁"
	silence  = "𓎼𓂋𓀁"
	of       = "𓈖"
	answer   = silence + of
	hearing  = "𓄔𓅓𓈖𓀀"
	with     = "𓎛𓈖𓂝"
	without  = "𓂜𓈖"
	writing  = "𓏞𓁟"
	saying   = "𓂋𓆓𓂧"
	end      = "𓇋𓅱𓆑𓊪𓅱"
	zero     = "𓄤"
	one      = "𓏺"
	two      = "𓏻"
	three    = "𓏼"
)

const (
	a = "𓍹𓀀𓍺"
	b = "𓍹𓀁𓍺"
	c = "𓍹𓀂𓍺"
	d = "𓍹𓀃𓍺"
	e = "𓍹𓀄𓍺"
)

func poem(first string, stanzas ...string) string {
	return opening + first + "\n" + strings.Join(append(stanzas, end), "\n") + "\n"
}

func stanza(like string, answers ...string) string {
	return likeness + like + "\n" + answer + strings.Join(answers, "\n"+answer)
}

func recite(t *testing.T, source, input string) string {
	t.Helper()
	program, err := Compile(source)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := Interpret(program, strings.NewReader(input), &output); err != nil {
		t.Fatal(err)
	}
	return output.String()
}

func TestSilencesAndPromises(t *testing.T) {
	say := writing + saying
	write := writing + silence
	const heh = "𓁨"
	for _, tc := range []struct {
		name, source, input, want string
	}{
		{"opening chords and gaps", poem(a+with+a+with+b+zero+c+three+d+e,
			stanza(of+zero,
				a+with+b+say+"𓀀",
				c+write+of+a+c,
				d+write+of+a+d,
				e+write+of+a+d+e)), "", "𓀀\n𓄤\n𓏽\n𓏽\n"},
		{"strict history, latest backwards match and snapshots", poem(a+with+b+with+c+a+two+b+with+a+c+three+b+c+d,
			stanza(of+zero, b+write+of+a+b, c+write+of+a+b+c, d+write+of+a+b+c),
			stanza(of+a+b, b+write+of+a+b)), "", "𓏻\n𓏻\n𓏻\n𓏽\n𓏽\n𓏽\n𓏽\n"},
		{"same-breath names cannot complete two positions", poem(a+b+a+one+b+with+c,
			stanza(of+zero, c+write+of+a+b+c)), "", two + "\n"},
		{"absence at call, in silence and at delivery", poem(a+with+b+with+c+a+b+a+with+d+c,
			stanza(of+three, a+without+b+say+"𓀀", a+without+c+say+"𓀁"),
			stanza(of+one, a+without+d+say+"𓀂"),
			stanza(of+two, a+without+c+say+"𓀃")), "", "𓀂\n𓀂\n𓀃\n𓀀\n"},
		{"oversized opening gap and likeness", poem(a+strings.Repeat(heh, 5)+b,
			stanza(of+a+b, b+write)), "", strings.Repeat(heh, 5) + "\n"},
		{"hear only if otherwise eligible, one number per promise", poem(a+with+c+b,
			stanza(hearing, a+without+c+write, a+write+of+b+a, a+write, b+write, b+write, b+write)), "02\u2003𓏼\t1", "𓏻 𓏺\n𓏼\n"},
		{"unreachable promises, heard EOF and allowed signs in names or sayings",
			poem("𓍹"+opening+"𓍺"+with+a,
				stanza(of+b+a, a+say+"𓍺", b+b),
				stanza(hearing, a+write),
				stanza(of+zero, "𓍹"+opening+"𓍺"+say+"𓍹"+opening)), "", "𓍹" + opening + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := recite(t, tc.source, tc.input); got != tc.want {
				t.Errorf("output %q, want %q", got, tc.want)
			}
		})
	}
}

func TestVerseAndStanzaOrder(t *testing.T) {
	say := writing + saying
	stanzas := [][]string{
		{of + zero, a + b + with + c, b + say + "𓀁", c + say + "𓀂"},
		{of + one, a + say + "𓀀", b + say + "𓀃", c + say + "𓀄"},
		{of + zero, b + d, c + say + "𓀅"},
		{of + zero, d + say + "𓀆"},
	}
	rng := rand.New(rand.NewSource(82))
	for i := 0; i < 32; i++ {
		rng.Shuffle(len(stanzas), func(i, j int) { stanzas[i], stanzas[j] = stanzas[j], stanzas[i] })
		var verses, second, third []string
		for _, lines := range stanzas {
			answers := lines[1:]
			rng.Shuffle(len(answers), func(i, j int) { answers[i], answers[j] = answers[j], answers[i] })
			verses = append(verses, stanza(lines[0], answers...))
			for _, line := range answers {
				if _, text, ok := strings.Cut(line, say); ok {
					switch text {
					case "𓀁", "𓀂", "𓀅":
						second = append(second, text)
					case "𓀃", "𓀄":
						third = append(third, text)
					}
				}
			}
		}
		// Breath 2 starts with the promise from breath 0. In breath 3,
		// the promises from breath 1 precede the one from breath 2.
		want := "𓀀 " + strings.Join(second, " ") + "\n" + strings.Join(third, " ") + " 𓀆\n"
		if got := recite(t, poem(a, verses...), ""); got != want {
			t.Fatalf("permutation %d: output %q, want %q", i, got, want)
		}
	}
	source := poem(a,
		stanza(hearing, a+b, a+c),
		stanza(of+zero, b+say+"𓀁", c+say+"𓀂"))
	if got := recite(t, source, "2 1"); got != "𓀂\n𓀁\n" {
		t.Fatalf("same-breath hearing order: got %q", got)
	}
}

func TestHearingAndStreaming(t *testing.T) {
	write := writing + silence
	say := writing + saying
	heh := strings.Repeat("𓁨", 6)
	source := poem(a, stanza(hearing, a+write, a+write))
	if got := recite(t, source, strings.Repeat("0", 70_000)+"1 "+heh); got != one+"\n"+heh+"\n" {
		t.Fatalf("long input or large value: got %q", got)
	}
	program, err := Compile(source)
	if err != nil {
		t.Fatal(err)
	}
	for _, word := range []string{"-1", "+2", "𓏺𓏺", "word"} {
		err := Interpret(program, strings.NewReader(word), io.Discard)
		if err == nil || !strings.HasPrefix(err.Error(), "3:1 ") || !strings.Contains(err.Error(), fmt.Sprintf("heard %q", word)) {
			t.Errorf("input %q: error %v", word, err)
		}
	}

	for _, tc := range []struct {
		name, source string
		lines        int
		hears        bool
	}{
		{"before hearing", poem(a+b, stanza(of+zero, a+say+"𓅣"), stanza(hearing, b+write)), 1, true},
		{"endless refrain", poem(a, stanza(of+zero, a+a, a+say+"𓅣")), 4, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := Compile(tc.source)
			if err != nil {
				t.Fatal(err)
			}
			input, inputWriter := io.Pipe()
			output, outputWriter := io.Pipe()
			defer input.Close()
			defer inputWriter.Close()
			defer output.Close()
			defer outputWriter.Close()
			result := make(chan error, 1)
			go func() { result <- Interpret(program, input, outputWriter) }()
			lines := make(chan string, tc.lines+1)
			go func() {
				reader := bufio.NewReader(output)
				for i := 0; i <= tc.lines; i++ {
					line, err := reader.ReadString('\n')
					if err != nil {
						return
					}
					lines <- line
				}
			}()
			receive := func(want string) {
				t.Helper()
				select {
				case line := <-lines:
					if line != want {
						t.Fatalf("got %q, want %q", line, want)
					}
				case <-time.After(5 * time.Second):
					t.Fatalf("the running recitation did not deliver %q", want)
				}
			}
			for i := 0; i < tc.lines; i++ {
				receive("𓅣\n")
			}
			if tc.hears {
				// The preceding line was read with no input supplied.
				go func() {
					fmt.Fprintln(inputWriter, "2")
					inputWriter.Close()
				}()
				receive(two + "\n")
			} else {
				output.Close()
			}
			select {
			case err := <-result:
				if tc.hears && err != nil {
					t.Fatal(err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("recitation did not stop")
			}
		})
	}
}

func TestValidation(t *testing.T) {
	first := opening + a
	like := likeness + of + zero
	for _, tc := range []struct {
		source, position, problem string
	}{
		{"", "1:1", opening},
		{"\n" + first + "\n" + end, "1:1", opening},
		{end, "1:1", opening},
		{first + "\n", "2:1", end},
		{first + "\n" + first + "\n" + end, "2:1", "opening"},
		{first + "\n" + end + "\n\n", "3:1", "follow the colophon"},
		{first + "\n" + end + a, "2:6", "colophon"},
		{first + "\n" + answer + a + a + "\n" + end, "2:1", "likeness"},
		{first + "\n" + like + "\n\n" + answer + a + a + "\n" + end, "2:1", "answer"},
		{first + "\n" + like + "\n" + end, "2:1", "answer"},
		{first + "\n" + like + "\n" + answer + a + a + "\n\n" + answer + a + a + "\n" + end, "5:1", "likeness"},
		{opening + "𓍹𓍺\n" + end, "1:5", "empty cartouche"},
		{opening + "𓍹𓀀\n" + end, "1:5", "unclosed cartouche"},
		{opening + "𓍹" + a + "\n" + end, "1:6", "nested cartouche"},
		{poem(a, stanza(of+a, a+a)), "2:7", "two names"},
		{poem(a, stanza(of+zero, a+writing+silence+of+a)), "3:14", "two names"},
		{poem(a, stanza(of+one+one, a+a)), "2:7", "𓏼, not 𓏺𓏺𓏺"},
		{poem(a, stanza(of+one+"𓁨", a+a)), "2:7", "𓏼, not 𓏺𓏺𓏺"},
		{poem(a, stanza(of+one+"𓍢", a+a)), "2:7", "𓏼, not 𓏺𓏺𓏺"},
		{poem(a, stanza(of+strings.Repeat("𓆐", 10), a+a)), "2:7", "𓏼, not 𓏺𓏺𓏺"},
		{poem(a, stanza(of+zero+one, a+a)), "2:7", "𓏼, not 𓏺𓏺𓏺"},
		{poem(a, likeness), "2:6", "heard"},
		{poem(a, stanza(hearing, a+writing+saying)), "3:13", "sign"},
		{poem(a, stanza(hearing, a+writing+b)), "3:10", "write"},
		{poem(a, stanza(of+zero, a)), "3:8", "name"},
		{poem(a + one), "1:9", "name"},
		{poem(one + a), "1:5", "name"},
		{poem(a + "𓀀"), "1:8", "name"},
		{poem(a, stanza(of+zero, b+a)), "3:5", "nobody speaks"},
		{poem(a, stanza(of+zero, a+without+b+a)), "3:10", "nobody speaks"},
		{poem(a, stanza(of+a+b, a+a)), "2:10", "nobody speaks"},
		{poem(a, stanza(of+zero, a+writing+silence+of+a+b)), "3:17", "nobody speaks"},
		{poem(a, stanza(of+zero, a+without+a+a)), "3:10", "both heard and absent"},
		{first + " \n" + end, "1:8", "U+0020"},
		{first + "\r", "1:8", "U+000D"},
		{"\ufeff" + first + "\n" + end, "1:1", "U+FEFF"},
		{first + "\n" + end + "\U00013430", "2:6", "U+13430"},
	} {
		t.Run(fmt.Sprintf("%s %s", tc.position, tc.problem), func(t *testing.T) {
			_, err := Compile(tc.source)
			if err == nil || !strings.HasPrefix(err.Error(), tc.position+" ") || !strings.Contains(err.Error(), tc.problem) {
				t.Errorf("error %v, want %q at %s", err, tc.problem, tc.position)
			}
		})
	}
	if _, err := Compile(strings.ReplaceAll(poem(a, "", stanza(of+zero, a+a), ""), "\n", "\r\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := Compile(first + "\n" + end); err != nil {
		t.Fatal(err)
	}
}
