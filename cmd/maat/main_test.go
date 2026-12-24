package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommandLine(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "Usage:"},
		{[]string{"--check"}, "Usage:"},
		{[]string{"𓂀.maat", "𓍯.maat"}, "Usage:"},
		{[]string{"latin.maat"}, "Expected a hieroglyphic file name"},
		{[]string{"--check", "𓂀.txt"}, "Expected a hieroglyphic file name"},
	} {
		if err := run(tc.args); err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("run(%q) returned %v, want %q", tc.args, err, tc.want)
		}
	}
}

func TestCheckMode(t *testing.T) {
	file := filepath.Join(t.TempDir(), "𓂀.maat")
	source := `𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦
𓆓𓂧𓌃𓇋𓈖𓍹𓀀𓍺
𓄣𓎼𓂋𓀁𓄔𓅓𓈖𓀀
𓆄𓎼𓂋𓀁𓈖𓍹𓀀𓍺𓏞𓁟𓎼𓂋𓀁
𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽`
	if err := os.WriteFile(file, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	// Reciting this poem would read the invalid number and fail.
	input, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer writer.Close()
	if _, err := writer.WriteString("not-a-number\n"); err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = input
	defer func() { os.Stdin = old }()
	if err := run([]string{"--check", file}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{file}, {"--check", file}} {
		if err := run(args); err == nil || !strings.HasPrefix(err.Error(), "1:1 expected the title") {
			t.Errorf("run(%q) returned %v", args, err)
		}
	}
}
