package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

var (
	from, to      string
	limit, offset int64
)

func init() {
	flag.StringVar(&from, "from", "", "file to read from")
	flag.StringVar(&to, "to", "", "file to write to")
	flag.Int64Var(&limit, "limit", 0, "limit of bytes to copy")
	flag.Int64Var(&offset, "offset", 0, "offset in input file")
}

func main() {
	flag.Parse()

	if from == "" || to == "" {
		fmt.Fprintln(os.Stderr, "both -from and -to are required")
		os.Exit(2)
	}

	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: copy -from FILE -to FILE [-offset N] [-limit N]")
		os.Exit(2)
	}

	if offset < 0 || limit < 0 {
		fmt.Fprintln(os.Stderr, "-offset and -limit must be non-negative")
		os.Exit(2)
	}

	if err := Copy(from, to, offset, limit); err != nil {
		log.Fatal(err)
	}
}
