package maat

import (
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListenerContext(t *testing.T) {
	listener, err := Compile(registerSpell("𓋴𓆓𓅓𓀀𓅓𓉐𓁦", "𓆓𓂧𓀀𓏛𓈖𓁦"))
	if err != nil {
		t.Fatal(err)
	}
	// A standalone program has no socket authority.
	err = Interpret(listener, nil, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "requires a listener") {
		t.Fatalf("standalone listener returned %v", err)
	}

	// A failed startup announcement must release the ephemeral port.
	var host socketHost
	out := streamWriter{w: io.Discard, remaining: 0}
	if err := host.serve(listener, &out); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("startup returned %v", err)
	}
	if host.listener == nil {
		t.Fatal("listener was never opened")
	}
	reopened, err := net.Listen("tcp4", host.listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	reopened.Close()
}

func TestListenerResolution(t *testing.T) {
	dir := t.TempDir()
	service := filepath.Join(dir, "𓂀.maat")
	listener := filepath.Join(dir, "𓈗.maat")
	src := registerSpell("𓋴𓆓𓅓𓀀𓅓𓉐𓐁𓂜𓐁𓂜𓅓𓈗", "𓊵𓅓𓉐")
	if err := os.WriteFile(service, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := CompileFile(service); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing listener returned %v", err)
	}
	for _, invalid := range []string{src, "invalid"} {
		if err := os.WriteFile(listener, []byte(invalid), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := CompileFile(service); err == nil || !strings.Contains(err.Error(), "𓈗.maat") {
			t.Fatalf("invalid listener returned %v", err)
		}
	}
	// A fresh compilation picks up edits without changing earlier programs.
	for _, test := range []struct{ sign, want string }{{"𓄿", "a"}, {"𓃀", "b"}} {
		source := registerSpell("𓆓𓂧𓀀𓅓𓏛" + test.sign)
		if err := os.WriteFile(listener, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		program, err := CompileFile(service)
		if err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		if err := Interpret(program, nil, &out); err != nil || out.String() != test.want {
			t.Fatalf("listener returned %q, %v", out.String(), err)
		}
	}
}

func TestStreamVerses(t *testing.T) {
	const read = "𓋴𓆓𓅓𓀀𓎛𓋴𓃀𓈖𓁚"
	const record = "𓏞𓁟𓎛𓋴𓃀𓈖𓁚"
	const line = "𓋴𓆓𓅓𓀀𓏛𓈖𓁟"
	const write = "𓆓𓂧𓀀𓏛𓈖𓁟"
	source := registerSpell(read, "𓋴𓆓𓅓𓀀𓏛𓅓𓁟𓁚", write,
		line, write, read, record, "𓊵𓅓𓉐", record)
	if got := execute(t, source, "3 a\x00bnext\r\n42"); got != "a\x00bnext\r\n42\n" {
		t.Fatalf("mixed reads returned %q", got)
	}
	source = registerSpell(line, "𓋴𓂧𓏛𓈖𓁟",
		"𓇋𓂋𓂜𓎛𓋴𓃀𓏛𓁟𓁚𓏻", "𓆓𓂧𓀀𓅓𓏛𓇳𓈖𓍯", "𓊵𓅓𓉐", "𓊵𓈖𓁟", record)
	for input, want := range map[string]string{"42\n": "42\n", "123\n": "No", "+1\n": "No"} {
		if got := execute(t, source, input); got != want {
			t.Errorf("input %q: got %q, want %q", input, got, want)
		}
	}
}

func TestStreamValidation(t *testing.T) {
	for _, tc := range []struct{ verse, want string }{
		{"𓋴𓆓𓅓𓀀𓅓𓉐𓂜", "5:1 Expected a port"},
		{"𓋴𓆓𓅓𓀀𓅓𓉐𓏿𓏾𓏾𓏼𓏿", "5:1 Expected a port"},
		{"𓋴𓆓𓅓𓀀𓅓𓉐𓏺", "5:1 Expected a listener name"},
		{"𓋴𓆓𓅓𓀀𓅓𓉐𓏺𓅓", "5:1 Unknown verse"},
		{"𓋴𓆓𓅓𓀀𓅓𓉐𓏺𓅓𓂀/𓂀", "5:10 Only hieroglyphs"},
		{"𓆓𓂧𓀀𓅓𓏛𓇳", "5:1 Unknown verse"},
		{"𓆓𓂧𓀀𓅓𓏛𓇳𓏻", "5:1 Unknown verse"},
		{"𓂝𓈖𓏛𓁚𓁚", "5:1 Splitting requires"},
		{"𓇋𓂋𓏛𓈖𓁚", "5:1 Missing blessing"},
		{"𓇋𓂋𓂜𓎛𓋴𓃀𓏛𓁟", "5:1 Unknown verse"},
	} {
		_, err := Compile(registerSpell(tc.verse))
		if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %s", tc.verse, err, tc.want)
		}
	}
}

func TestStreamLimits(t *testing.T) {
	source := registerSpell("𓂞𓈖𓀀𓈖𓁚𓊵𓏺", "𓅱𓎛𓅓𓀀𓌃𓈖𓁚", "𓊵𓈖𓁚")
	body, err := Compile(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := executeProgram(body, nil, io.Discard, 10); err == nil {
		t.Fatal("infinite loop escaped instruction budget")
	}
	out := streamWriter{w: io.Discard, remaining: 3}
	if _, err := out.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}
	if _, err := out.Write([]byte("d")); err != io.ErrShortWrite {
		t.Fatalf("expected output limit, got %v", err)
	}
}
