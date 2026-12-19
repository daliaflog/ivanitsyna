package logger

import "testing"

func TestLogger(t *testing.T) {
	if Setup("bad") == nil {
		t.Fatal("accepted unknown level")
	}
}
