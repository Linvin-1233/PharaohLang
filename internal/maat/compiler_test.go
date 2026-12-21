package maat

import (
	"strings"
	"testing"
)

func TestStrokeRuns(t *testing.T) {
	run := strings.Repeat("𓏺", 100000)
	source := spell(spelling[vNames], "𓏎𓈖𓀀𓈖𓁟𓏐"+run, "𓂞𓈖𓀀𓈖𓁚𓊵"+run, spelling[vOath])
	program, err := Compile(source)
	if err != nil || len(program) != 2 || program[0].amount != 100000 || program[1].amount != 100000 {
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

func TestExpandedBlockDoesNotOverwriteSibling(t *testing.T) {
	const gifts = "𓏎𓈖𓀀𓈖𓁠𓏐𓏺𓈖𓁟𓏐𓏺𓈖𓁚𓂜𓏐"
	const weigh = "𓇋𓂋𓅱𓂧𓈖𓄣𓈖𓁠𓂋𓄣𓈖𓁚"
	const end = "𓊵𓈖𓁠"
	// Each report expands to three statements. The second block must
	// retain its own storage even when the first outgrows its estimate.
	source := spell(spelling[vNames], gifts, weigh, spelling[vReport], end,
		weigh, "𓏞𓁟𓎛𓋴𓃀𓈖𓁠", end, spelling[vReport], spelling[vOath])
	const report = "𓏺𓂜𓏺𓂜𓂜"
	if got := execute(t, source, ""); got != report+"1\n"+report {
		t.Fatal(got)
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
