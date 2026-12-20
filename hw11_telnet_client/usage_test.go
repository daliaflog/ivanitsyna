package main

import (
	"strings"
	"testing"
)

func TestInvalidUsage(t *testing.T) {
	const usage = "usage: go-telnet [--timeout=10s] host port\n"

	for _, args := range [][]string{
		nil,
		{"host"},
		{"", "80"},
		{"host", ""},
		{"host", "80", "extra"},
		{"-timeout=0s", "host", "80"},
		{"-timeout=-1s", "host", "80"},
		{"-timeout=3s"},
	} {
		var stderr strings.Builder

		if code := run(args, &stderr); code != 2 || stderr.String() != usage {
			t.Errorf("аргументы %q, код %d, подсказка %q", args, code, stderr.String())
		}
	}
}

func TestFlags(t *testing.T) {
	for arg, want := range map[string]int{"-h": 0, "-timeout=oops": 2, "-unknown": 2} {
		var stderr strings.Builder

		if code := run([]string{arg}, &stderr); code != want || !strings.Contains(stderr.String(), "usage: go-telnet") {
			t.Errorf("флаг %q, код %d, вывод %q", arg, code, stderr.String())
		}
	}
}
