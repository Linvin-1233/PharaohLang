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
	// Running this program would require input.
	file := filepath.Join(t.TempDir(), "𓂀.maat")
	source := `𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦
𓆓𓂧𓌃𓇋𓈖𓏌𓅱𓀀
𓇋𓈖𓆓𓁷𓎡𓊹𓉻𓎟𓐙𓂝𓏏𓏭𓁦𓁦
𓇋𓅱𓀀𓂋𓐍𓎡𓅱𓇋𓂋𓈖𓎡
𓋴𓆓𓅓𓀀𓎛𓋴𓃀𓈖𓁚
𓂜𓈖𓅓𓎛𓀀𓅓𓏏𓐍𓈖𓍝
𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽`
	if err := os.WriteFile(file, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"--check", file}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{file}, {"--check", file}} {
		if err := run(args); err == nil || !strings.HasPrefix(err.Error(), "1:1 Expected the title") {
			t.Errorf("run(%q) returned %v", args, err)
		}
	}
}
