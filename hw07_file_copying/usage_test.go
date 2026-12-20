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

	for _, args := range [][]string{nil, {"-from", "file"}, {"-to", "file"}} {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestInvalidUsage$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "OTUS_TEST_USAGE=1")
		_, err := cmd.Output()

		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 2 ||
			strings.TrimSpace(string(exit.Stderr)) != "both -from and -to are required" {
			t.Fatalf("аргументы %q, ошибка %v, ожидался код 2 и подсказка", args, err)
		}
	}
}
