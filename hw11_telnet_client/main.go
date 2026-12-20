package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	flags := flag.NewFlagSet("go-telnet", flag.ContinueOnError)
	flags.SetOutput(stderr)

	// P.S. Do not rush to throw context down, think think if it is useful with blocking operation?
	timeout := flags.Duration("timeout", 10*time.Second, "connection timeout")
	flags.Usage = func() {
		fmt.Fprintf(stderr, "usage: go-telnet [--timeout=%s] host port\n", flags.Lookup("timeout").DefValue)
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if flags.NArg() != 2 || flags.Arg(0) == "" || flags.Arg(1) == "" || *timeout <= 0 {
		flags.Usage()
		return 2
	}

	addr := net.JoinHostPort(flags.Arg(0), flags.Arg(1))
	c := NewTelnetClient(addr, *timeout, os.Stdin, os.Stdout)
	if err := c.Connect(); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	defer c.Close()

	fmt.Fprintln(stderr, "Connected to", addr)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	defer signal.Stop(stop)

	sent, received := make(chan error, 1), make(chan error, 1)
	go func() { sent <- c.Send() }()

	go func() { received <- c.Receive() }()

	select {
	case <-stop:
		fmt.Fprintln(stderr, "Interrupted")
	case err := <-sent:
		report(stderr, "EOF", err)
	case err := <-received:
		report(stderr, "Connection closed by peer", err)
	}

	return 0
}

func report(stderr io.Writer, message string, err error) {
	if err != nil {
		fmt.Fprintln(stderr, err)
		return
	}

	fmt.Fprintln(stderr, message)
}
