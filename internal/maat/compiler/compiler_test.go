package compiler

import (
	"strings"
	"testing"
)

func spell(lines ...string) string {
	verses := []string{spelling[vTitle], spelling[vSpeaker], spelling[vHail]}
	verses = append(verses, lines...)
	return strings.Join(append(verses, spelling[vFourfold]), "\n")
}

func TestCompileLeavesReferencesUnresolved(t *testing.T) {
	for _, test := range []struct {
		source string
		op     Operation
	}{
		{spell("𓆓𓂧𓌃𓈖𓂀"), Call},
		{spell(spelling[vNames], "𓋴𓆓𓅓𓀀𓅓𓉐𓏺𓅓𓂀", spelling[vStop], spelling[vOath]), ServeTCP},
		{spell(spelling[vNames], "𓍝𓈖𓌃𓈖𓂀", "𓏎𓈖𓀀𓏛𓄿", spelling[vStop], spelling[vExpect], spelling[vStop], spelling[vOath]), TestSubject},
	} {
		program, err := Compile(test.source)
		if err != nil {
			t.Fatal(err)
		}
		ref := program[0]
		if ref.Op != test.op || ref.Text != "𓂀" || ref.Body != nil {
			t.Fatalf("unexpected file reference: %+v", ref)
		}
	}
}

func TestSuiteValidation(t *testing.T) {
	const subject = "𓍝𓈖𓌃𓈖𓂀"
	const trial = "𓏎𓈖𓀀𓏛𓄿"
	const write = "𓆓𓂧𓀀𓅓𓏛𓄿"
	for _, tc := range []struct {
		lines []string
		want  string
	}{
		{[]string{subject}, "6:1 Expected a test case"},
		{[]string{subject, trial, write}, "8:1 Expected the output assertion"},
		{[]string{subject, trial, write, spelling[vExpect]}, "9:1 Expected at least one register verse"},
		{[]string{subject, trial, "𓅱𓎛𓅓𓀀𓌃𓈖𓁚", spelling[vExpect], write}, "7:1 Missing blessing"},
		{[]string{subject + "/𓂀"}, "5:6 Only hieroglyphs"},
	} {
		lines := append([]string{spelling[vNames]}, tc.lines...)
		_, err := Compile(spell(append(lines, spelling[vOath])...))
		if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("got %v, want %s", err, tc.want)
		}
	}
}

func TestStrokeRuns(t *testing.T) {
	run := strings.Repeat("𓏺", 100000)
	source := spell(spelling[vNames], "𓏎𓈖𓀀𓈖𓁟𓏐"+run, "𓂞𓈖𓀀𓈖𓁚𓊵"+run, spelling[vOath])
	program, err := Compile(source)
	if err != nil || len(program) != 2 || program[0].Amount != 100000 || program[1].Amount != 100000 {
		t.Fatalf("incorrect stroke counts: %+v, %v", program, err)
	}
	for _, invalid := range []string{"", "𓂀", "𓂀" + run, run + "𓂀", run + "𓂀" + run, run + "𓏺"[:3]} {
		if isStrokeRun(invalid) {
			t.Fatalf("accepted malformed run of length %d", len(invalid))
		}
	}
}

func TestOfferingLines(t *testing.T) {
	const gifts = "𓏎𓈖𓀀𓈖𓁠𓏐𓏺𓈖𓁟𓏐𓏺𓈖𓁚𓂜𓏐"
	for src, want := range map[string]string{
		spell(spelling[vNames], gifts, "𓏎𓈖𓀀𓈖𓁚𓏐𓏺"):     "6:1 Duplicate deity 𓁚 in the opening offerings",
		spell(spelling[vNames], gifts+"𓈖"):            "5:1 Unknown verse",
		spell(spelling[vNames], gifts, "𓂀\U0001F600"): "6:2 Only hieroglyphs are allowed, found U+1F600",
		spell(gifts): "4:1 Expected a denial or the purity refrain",
	} {
		if _, err := Compile(strings.ReplaceAll(src, "\n", "\r\n")); err == nil || err.Error() != want {
			t.Errorf("got %v, want %s", err, want)
		}
	}
}

func TestSpellStructure(t *testing.T) {
	valid := spell(spelling[vEmit])
	pure := spelling[vPure]
	for source, want := range map[string]string{
		strings.Replace(valid, spelling[vSpeaker], spelling[vHail], 1): "2:1 Expected the recitation",
		strings.Replace(valid, spelling[vHail], spelling[vFlip], 1):    "3:1 Expected the greeting",
		spell():                                  "4:1 Expected at least one denial",
		spell(spelling[vClose]):                  "4:1 Unmatched closing denial",
		spell(spelling[vNames], spelling[vOath]): "5:1 Expected at least one register verse",
		spell(spelling[vNames], spelling[vFlip], spelling[vOath]): "5:1 Expected a register verse",
		spell(spelling[vNames], "𓂞𓈖𓀀𓈖𓁚𓊵𓏺"):                        "6:1 Expected the denial about the scales",
		valid + "\n" + pure:          "6:1 Unexpected verse",
		spell(spelling[vEmit], pure): "6:1 Expected purity refrain 2",
		strings.Replace(valid, spelling[vFourfold], strings.Repeat(pure+"\n", 3), 1): "8:1 Expected purity refrain 4",
	} {
		if _, err := Compile(source); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("got %v, want %q", err, want)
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
