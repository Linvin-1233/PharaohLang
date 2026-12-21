package maat

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNestedCalls(t *testing.T) {
	dir := t.TempDir()
	for name, source := range map[string]string{
		"𓂀": registerSpell("𓋴𓆓𓅓𓀀𓎛𓋴𓃀𓈖𓁚", "𓆓𓂧𓌃𓈖𓏽", "𓏞𓁟𓎛𓋴𓃀𓈖𓁚"),
		"𓏽": registerSpell("𓆓𓂧𓌃𓈖𓏻", "𓆓𓂧𓌃𓈖𓏻"),
		"𓏻": registerSpell("𓂞𓈖𓀀𓈖𓁚𓊵𓈖𓁚"),
	} {
		if err := os.WriteFile(filepath.Join(dir, name+".maat"), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	program, err := CompileFile(filepath.Join(dir, "𓂀.maat"))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := Interpret(program, strings.NewReader("6"), &out); err != nil || out.String() != "24\n" {
		t.Fatalf("nested calls: %q, %v", out.String(), err)
	}
	// Reading, three calls, two additions and writing share one budget.
	if err := executeProgram(program, strings.NewReader("6"), io.Discard, 6); err == nil {
		t.Fatal("calls escaped the caller's instruction budget")
	}
}

func TestCallStateAndReturn(t *testing.T) {
	dir := t.TempDir()
	const read = "𓋴𓆓𓅓𓀀𓏛𓈖𓁟"
	const write = "𓆓𓂧𓀀𓏛𓈖𓁟"
	for name, src := range map[string]string{
		"𓂀": registerSpell(read, "𓆓𓂧𓌃𓈖𓁟", write),
		"𓁟": registerSpell("𓇋𓂋𓏛𓈖𓁟𓄿𓈙", write, read, "𓊵𓅓𓉐", "𓊵𓈖𓁟", write),
		"𓃀": spell("𓂜𓋴𓌳𓄿𓀀", "𓆓𓂧𓌃𓈖𓂀", "𓂜𓋴𓂋𓅓𓁿𓀀"),
	} {
		if err := os.WriteFile(filepath.Join(dir, name+".maat"), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	p, err := CompileFile(filepath.Join(dir, "𓃀.maat"))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := Interpret(p, strings.NewReader("a\nb\n"), &out); err != nil || out.String() != "a\nb\n𓏺" {
		t.Fatalf("call state: %q, %v", out.String(), err)
	}
	if err := Interpret(p, strings.NewReader("a\n"), io.Discard); err == nil || !strings.Contains(err.Error(), "𓁟.maat: 7:1") {
		t.Fatalf("missing location in called file: %v", err)
	}
}

func TestCallValidation(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "𓂀.maat")
	const invoke = "𓆓𓂧𓌃𓈖"
	for _, invalid := range []string{"", "../𓂀", "𓂀.maat", "𓁟/𓂀"} {
		if _, err := Compile(spell(invoke + invalid)); err == nil {
			t.Fatalf("accepted invalid stem %q", invalid)
		}
	}
	// The initial bit is clear. Even this skipped loop must be linked.
	src := spell("𓂜𓋴𓎛𓈎𓂋𓀀", invoke+"𓁟", "𓂜𓋴𓅓𓂋𓀀")
	if err := os.WriteFile(file, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := CompileFile(file); err == nil || !strings.Contains(err.Error(), "5:1 Cannot load 𓁟.maat") {
		t.Fatalf("missing dependency: %v", err)
	}
	for _, name := range []string{"𓂀", "𓁟"} {
		if err := os.WriteFile(filepath.Join(dir, "𓁟.maat"), []byte(spell(invoke+name)), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := CompileFile(file); err == nil || !strings.Contains(err.Error(), "Circular reference to "+name+".maat") {
			t.Fatalf("cycle: %v", err)
		}
	}
}

func TestSuiteSubjectAndMismatch(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) string {
		file := filepath.Join(dir, name+".maat")
		if err := os.WriteFile(file, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	src := registerSpell("𓍝𓈖𓌃𓈖𓂀", "𓏎𓈖𓀀𓏛𓄿", "𓆓𓂧𓀀𓅓𓏛𓄿𓈙",
		"𓍝𓈖𓏛𓁟", "𓆓𓂧𓀀𓅓𓏛𓄿")
	file := write("𓍝", src)
	if _, err := CompileFile(file); err == nil {
		t.Fatal("accepted missing subject")
	}
	write("𓂀", src)
	if _, err := CompileFile(file); err == nil {
		t.Fatal("accepted recursive suite")
	}
	write("𓂀", registerSpell("𓋴𓆓𓅓𓀀𓏛𓈖𓁟", "𓆓𓂧𓀀𓏛𓈖𓁟"))
	program, err := CompileFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var report strings.Builder
	if err := Interpret(program, nil, &report); err == nil || !strings.Contains(report.String(), "FAIL a (line 6): line 8, byte 2") {
		t.Fatalf("missed trailing newline: %v, %q", err, report.String())
	}
}

func TestExpandedBlockDoesNotOverwriteSibling(t *testing.T) {
	const gifts = "𓏎𓈖𓀀𓈖𓁠𓏐𓏺𓈖𓁟𓏐𓏺𓈖𓁚𓂜𓏐"
	const weigh = "𓇋𓂋𓅱𓂧𓈖𓄣𓈖𓁠𓂋𓄣𓈖𓁚"
	const end = "𓊵𓈖𓁠"
	// Each report expands to three statements. The second block must
	// retain its own storage even when the first outgrows its estimate.
	source := registerSpell(gifts, weigh, "𓆓𓂧𓁟𓎛𓋴𓃀𓊵𓈖𓊹𓏥", end,
		weigh, "𓏞𓁟𓎛𓋴𓃀𓈖𓁠", end, "𓆓𓂧𓁟𓎛𓋴𓃀𓊵𓈖𓊹𓏥")
	const report = "𓏺𓂜𓏺𓂜𓂜"
	if got := execute(t, source, ""); got != report+"1\n"+report {
		t.Fatal(got)
	}
}
