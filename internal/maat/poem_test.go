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
	title               = "𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦"
	recitation          = "𓆓𓂧𓌃𓇋𓈖"
	heart               = "𓄣" + silence
	silence             = "𓎼𓂋𓀁"
	of                  = "𓈖"
	feather             = "𓆄" + silence + of
	hearing             = "𓄔𓅓𓈖𓀀"
	with                = "𓎛𓈖𓂝"
	denial              = "𓂜𓆓𓂧𓀀"
	writing             = "𓏞𓁟"
	saying              = "𓂋𓆓𓂧"
	declarationOfPurity = "𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽"
	zero                = "𓄤"
	one                 = "𓏺"
	two                 = "𓏻"
	three               = "𓏼"
)

const (
	a = "𓍹𓀀𓍺"
	b = "𓍹𓀁𓍺"
	c = "𓍹𓀂𓍺"
	d = "𓍹𓀃𓍺"
	e = "𓍹𓀄𓍺"
)

func poem(recited string, stanzas ...string) string {
	return title + "\n" + recitation + recited + "\n" + strings.Join(append(stanzas, declarationOfPurity), "\n") + "\n"
}

func stanza(heartBody string, feathers ...string) string {
	return heart + heartBody + "\n" + feather + strings.Join(feathers, "\n"+feather)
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

func TestSilencesAndWeighings(t *testing.T) {
	say := writing + saying
	write := writing + silence
	const heh = "𓁨"
	for _, tc := range []struct {
		name, source, input, want string
	}{
		{"recitation chords and gaps", poem(a+with+a+with+b+zero+c+three+d+e,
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
		{"denial at call, in silence and at delivery", poem(a+with+b+with+c+a+b+a+with+d+c,
			stanza(of+three, a+denial+b+say+"𓀀", a+denial+c+say+"𓀁"),
			stanza(of+one, a+denial+d+say+"𓀂"),
			stanza(of+two, a+denial+c+say+"𓀃")), "", "𓀂\n𓀂\n𓀃\n𓀀\n"},
		{"oversized recitation gap and heart", poem(a+strings.Repeat(heh, 5)+b,
			stanza(of+a+b, b+write)), "", strings.Repeat(heh, 5) + "\n"},
		{"hear only if otherwise eligible, one number per weighing", poem(a+with+c+b,
			stanza(hearing, a+denial+c+write, a+write+of+b+a, a+write, b+write, b+write, b+write)), "02\u2003𓏼\t1", "𓏻 𓏺\n𓏼\n"},
		{"unreachable weighings, heard EOF and allowed signs in names or sayings",
			poem("𓍹"+recitation+"𓍺"+with+a,
				stanza(of+b+a, a+say+"𓍺", b+b),
				stanza(hearing, a+write),
				stanza(of+zero, "𓍹"+recitation+"𓍺"+say+"𓍹"+recitation)), "", "𓍹" + recitation + "\n"},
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
			feathers := lines[1:]
			rng.Shuffle(len(feathers), func(i, j int) { feathers[i], feathers[j] = feathers[j], feathers[i] })
			verses = append(verses, stanza(lines[0], feathers...))
			for _, line := range feathers {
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
		// Breath 2 starts with the weighing from breath 0. In breath 3,
		// the weighings from breath 1 precede the one from breath 2.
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
		if err == nil || !strings.HasPrefix(err.Error(), "4:1 ") || !strings.Contains(err.Error(), fmt.Sprintf("heard %q", word)) {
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
	recited := title + "\n" + recitation + a
	laidHeart := heart + of + zero
	for _, tc := range []struct {
		source, position, problem string
	}{
		{"", "1:1", "expected the title " + title},
		{recitation + a + "\n" + declarationOfPurity, "1:1", "expected the title " + title},
		{"\n" + recited + "\n" + declarationOfPurity, "1:1", "expected the title " + title},
		{recitation + a + "\n" + recited + "\n" + declarationOfPurity, "1:1", "expected the title " + title},
		{declarationOfPurity, "1:1", "expected the title " + title},
		{title + a + "\n" + recited, "1:26", "title must stand alone"},
		{title + "\n" + recited, "2:1", "title must be the first line and cannot be repeated"},
		{recited + "\n" + title + "\n" + declarationOfPurity, "3:1", "title must be the first line and cannot be repeated"},
		{title + "\n\n", "3:1", "expected the recitation " + recitation},
		{title + "\n" + declarationOfPurity, "2:1", "expected the recitation " + recitation},
		{title + "\n" + recitation + "\n" + declarationOfPurity, "2:6", "name"},
		{recited + "\n", "3:1", "missing its declaration of purity " + declarationOfPurity},
		{recited + "\n" + recitation + a + "\n" + declarationOfPurity, "3:1", "recitation must follow the title and cannot be repeated"},
		{recited + "\n" + declarationOfPurity + "\n\n", "4:1", "follow the declaration of purity"},
		{recited + "\n" + declarationOfPurity + "\n" + declarationOfPurity, "4:1", "follow the declaration of purity"},
		{recited + "\n" + declarationOfPurity + a, "3:10", "declaration of purity"},
		{recited + "\n" + feather + a + a + "\n" + declarationOfPurity, "3:1", "a feather must follow its heart without a blank line"},
		{recited + "\n" + laidHeart + "\n\n" + feather + a + a + "\n" + declarationOfPurity, "3:1", "a heart needs at least one feather; a blank line ends the stanza"},
		{recited + "\n" + laidHeart + "\n" + declarationOfPurity, "3:1", "a heart needs at least one feather"},
		{recited + "\n" + laidHeart + "\n" + feather + a + a + "\n\n" + feather + a + a + "\n" + declarationOfPurity, "6:1", "a feather must follow its heart without a blank line"},
		{poem(a, laidHeart+"\n"+silence+of+a+a), "4:1", "expected a heart, a feather, or the declaration of purity"},
		{poem(a, "𓄣"+of+zero), "3:2", "expected silence after 'heart'"},
		{poem(a, laidHeart+"\n𓆄"+of+a+a), "4:2", "expected silence after 'feather'"},
		{poem(a, laidHeart+"\n𓆄"+silence+a+a), "4:5", "expected 'of' after silence in the feather"},
		{title + "\n" + recitation + "𓍹𓍺\n" + declarationOfPurity, "2:6", "empty cartouche"},
		{title + "\n" + recitation + "𓍹𓀀\n" + declarationOfPurity, "2:6", "unclosed cartouche"},
		{title + "\n" + recitation + "𓍹" + a + "\n" + declarationOfPurity, "2:7", "nested cartouche"},
		{poem(a, stanza(of+a, a+a)), "3:6", "two names"},
		{poem(a, stanza(of+zero, a+writing+silence+of+a)), "4:15", "two names"},
		{poem(a, stanza(of+one+one, a+a)), "3:6", "𓏼, not 𓏺𓏺𓏺"},
		{poem(a, stanza(of+one+"𓁨", a+a)), "3:6", "𓏼, not 𓏺𓏺𓏺"},
		{poem(a, stanza(of+one+"𓍢", a+a)), "3:6", "𓏼, not 𓏺𓏺𓏺"},
		{poem(a, stanza(of+strings.Repeat("𓆐", 10), a+a)), "3:6", "𓏼, not 𓏺𓏺𓏺"},
		{poem(a, stanza(of+zero+one, a+a)), "3:6", "𓏼, not 𓏺𓏺𓏺"},
		{poem(a, heart), "3:5", "heard"},
		{poem(a, stanza(hearing, a+writing+saying)), "4:14", "sign"},
		{poem(a, stanza(hearing, a+writing+b)), "4:11", "write"},
		{poem(a, stanza(of+zero, a)), "4:9", "name"},
		{poem(a + one), "2:10", "name"},
		{poem(one + a), "2:6", "name"},
		{poem(a + "𓀀"), "2:9", "name"},
		{poem(a, stanza(of+zero, b+a)), "4:6", "nobody speaks"},
		{poem(a, stanza(of+zero, a+denial+b+a)), "4:13", "nobody speaks"},
		{poem(a, stanza(of+a+b, a+a)), "3:9", "nobody speaks"},
		{poem(a, stanza(of+zero, a+writing+silence+of+a+b)), "4:18", "nobody speaks"},
		{poem(a, stanza(of+zero, a+denial+a+a)), "4:13", "one feather cannot both listen for and deny"},
		{recited + " \n" + declarationOfPurity, "2:9", "U+0020"},
		{recited + "\r", "2:9", "U+000D"},
		{"\ufeff" + recited + "\n" + declarationOfPurity, "1:1", "U+FEFF"},
		{recited + "\n" + declarationOfPurity + "\U00013430", "3:10", "U+13430"},
	} {
		t.Run(fmt.Sprintf("%s %s", tc.position, tc.problem), func(t *testing.T) {
			_, err := Compile(tc.source)
			if err == nil || !strings.HasPrefix(err.Error(), tc.position+" ") || !strings.Contains(err.Error(), tc.problem) {
				t.Errorf("error %v, want %q at %s", err, tc.problem, tc.position)
			}
		})
	}
}

func TestBlankLinesBetweenParts(t *testing.T) {
	source := poem(a, "", stanza(of+zero, a+a), "", stanza(of+zero, a+a), "")
	source = strings.Replace(source, title+"\n", title+"\n\n", 1)
	for _, source := range []string{source, strings.ReplaceAll(source, "\n", "\r\n"),
		title + "\n" + recitation + a + "\n" + declarationOfPurity,
		title + "\n\n" + recitation + a + "\n\n" + declarationOfPurity + "\n"} {
		if _, err := Compile(source); err != nil {
			t.Errorf("valid poem: %v", err)
		}
	}
}
