package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestInvalidUsage(t *testing.T) {
	if os.Getenv("OTUS_TEST_USAGE") == "1" {
		os.Args = append(os.Args[:1], os.Args[3:]...)
		main()
		return
	}

	const missing = "both -from and -to are required"
	const negative = "-offset and -limit must be non-negative"

	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, missing},
		{[]string{"-from", "file"}, missing},
		{[]string{"-to", "file"}, missing},
		{[]string{"-from", "a", "-to", "b", "-offset=-1"}, negative},
		{[]string{"-from", "a", "-to", "b", "-limit=-1"}, negative},
		{[]string{"-from", "a", "-to", "b", "extra"}, "usage: copy -from FILE -to FILE [-offset N] [-limit N]"},
	} {
		args := tc.args
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestInvalidUsage$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "OTUS_TEST_USAGE=1")
		_, err := cmd.Output()

		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 2 ||
			strings.TrimSpace(string(exit.Stderr)) != tc.want {
			t.Fatalf("аргументы %q, ошибка %v, ожидался код 2 и подсказка", args, err)
		}
	}
}
