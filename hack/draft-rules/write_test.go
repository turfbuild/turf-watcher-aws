package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A draft does not overwrite a file that is there, which is owned by hand
// once reviewed, unless -force says so.
func TestWriteNew(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "eks.go")
	if err := writeNew(path, []byte("draft"), false); err != nil {
		t.Fatal(err)
	}
	if err := writeNew(path, []byte("again"), false); err == nil {
		t.Error("overwrote a file that was there")
	}
	if b, _ := os.ReadFile(path); string(b) != "draft" {
		t.Errorf("the file is %q", b)
	}
	if err := writeNew(path, []byte("forced"), true); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != "forced" {
		t.Errorf("the file is %q", b)
	}
}
