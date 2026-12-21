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
	if err := run([]string{"--check", "../../examples/𓊵.maat"}); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "𓂀.maat")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{file}, {"--check", file}} {
		if err := run(args); err == nil || !strings.HasPrefix(err.Error(), "1:1 Expected the title") {
			t.Errorf("run(%q) returned %v", args, err)
		}
	}
}
