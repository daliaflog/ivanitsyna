package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"time"
)

func main() {
	// P.S. Do not rush to throw context down, think think if it is useful with blocking operation?
	timeout := flag.Duration("timeout", 10*time.Second, "connection timeout")
	flag.Parse()

	if flag.NArg() != 2 || flag.Arg(0) == "" || flag.Arg(1) == "" || *timeout <= 0 {
		fmt.Fprintln(os.Stderr, "usage: go-telnet [--timeout=10s] host port")
		os.Exit(2)
	}

	addr := net.JoinHostPort(flag.Arg(0), flag.Arg(1))
	c := NewTelnetClient(addr, *timeout, os.Stdin, os.Stdout)
	if err := c.Connect(); err != nil {
		log.Fatal(err)
	}

	defer c.Close()

	fmt.Fprintln(os.Stderr, "Connected to", addr)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	defer signal.Stop(stop)

	sent, received := make(chan error, 1), make(chan error, 1)
	go func() { sent <- c.Send() }()

	go func() { received <- c.Receive() }()

	select {
	case <-stop:
		log.Print("Interrupted")
	case err := <-sent:
		report("EOF", err)
	case err := <-received:
		report("Connection closed by peer", err)
	}
}

func report(message string, err error) {
	if err != nil {
		log.Print(err)
		return
	}

	log.Print(message)
}
