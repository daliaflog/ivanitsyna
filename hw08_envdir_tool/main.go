package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: envdir DIR COMMAND [ARG...]")
		os.Exit(2)
	}

	env, err := ReadDir(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	os.Exit(RunCmd(os.Args[2:], env))
}
