package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadDir(t *testing.T) {
	dir := t.TempDir()

	for k, v := range map[string]string{"A": "  x\x00y \t\nignored", "B": "", "C": "\n", "D": "last", "bad=name": "abc"} {
		if err := os.WriteFile(filepath.Join(dir, k), []byte(v), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	got, err := ReadDir(dir)
	want := Environment{"A": {Value: "  x\ny"}, "B": {NeedRemove: true}, "C": {}, "D": {Value: "last"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, err)
	}

	if _, err = ReadDir(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing directory")
	}
}
