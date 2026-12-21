package scripts_test

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const version = "v0.1.0-alpha.1"

var executable = []byte("#!/bin/sh\nprintf maat-installer-fixture\n")

func writeFile(t *testing.T, path string, data []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T, system, arch, kind string) string {
	t.Helper()
	dir := t.TempDir()
	name := fmt.Sprintf("maat_%s_%s_%s", version, system, arch)
	if system == "windows" {
		name += ".zip"
	} else {
		name += ".tar.gz"
	}
	file, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	entry := "maat"
	payload := executable
	if kind == "empty-executable" {
		payload = nil
	}
	if system == "windows" {
		entry += ".exe"
	}
	if kind == "unexpected-entry" {
		entry = "../outside"
	}
	if system == "windows" {
		writer := zip.NewWriter(file)
		out, err := writer.Create(entry)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := out.Write(payload); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
	} else {
		compressed := gzip.NewWriter(file)
		writer := tar.NewWriter(compressed)
		if err := writer.WriteHeader(&tar.Header{Name: entry, Mode: 0755, Size: int64(len(payload))}); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write(payload); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		if err := compressed.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if kind == "corrupt-archive" {
		data = data[:len(data)/2]
		writeFile(t, filepath.Join(dir, name), data, 0600)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	if kind == "bad-checksum" {
		digest = strings.Repeat("0", 64)
	}
	manifest := digest + " *" + name + "\n"
	if kind == "missing-checksum" {
		manifest = digest + " *another-file\n"
	}
	if kind == "duplicate-checksum" {
		manifest += manifest
	}
	writeFile(t, filepath.Join(dir, "checksums.txt"), []byte(manifest), 0600)
	return dir
}

func requireContent(t *testing.T, path string, want []byte) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != string(want) {
		t.Fatalf("%s: content %q, error %v; want %q", path, data, err, want)
	}
}
