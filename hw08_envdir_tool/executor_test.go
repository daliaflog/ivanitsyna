package main

import (
	"os"
	"testing"
)

func TestRunCmd(t *testing.T) {
	if os.Getenv("OTUS_CHILD") == "yes" {
		if _, ok := os.LookupEnv("OTUS_REMOVE"); !ok && os.Getenv("OTUS_KEEP") == "ok" {
			os.Exit(17)
		}

		os.Exit(2)
	}

	t.Setenv("OTUS_REMOVE", "old")
	t.Setenv("OTUS_KEEP", "ok")
	env := Environment{"OTUS_CHILD": {Value: "yes"}, "OTUS_REMOVE": {NeedRemove: true}}

	if code := RunCmd([]string{os.Args[0], "-test.run=^TestRunCmd$"}, env); code != 17 {
		t.Fatal(code)
	}

	if os.Getenv("OTUS_REMOVE") != "old" || RunCmd(nil, nil) == 0 {
		t.Fatal("invalid environment or exit status")
	}
}
