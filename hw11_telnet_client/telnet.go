package main

import (
	"io"
	"net"
	"time"
)

type TelnetClient interface {
	Connect() error
	io.Closer
	Send() error
	Receive() error
}

// NewTelnetClient создаёт клиент с заданными потоками ввода и вывода. Соединение открывает Connect.
func NewTelnetClient(address string, timeout time.Duration, in io.ReadCloser, out io.Writer) TelnetClient {
	return &client{address: address, timeout: timeout, in: in, out: out}
}

// P.S. Author's solution takes no more than 50 lines.
type client struct {
	address string
	timeout time.Duration
	in      io.ReadCloser
	out     io.Writer
	conn    net.Conn
}

// Connect устанавливает TCP-соединение с сервером с учётом заданного времени ожидания.
func (c *client) Connect() error {
	conn, err := net.DialTimeout("tcp", c.address, c.timeout)
	if err != nil {
		return err
	}

	c.conn = conn

	return nil
}

// Close закрывает соединение с сервером.
func (c *client) Close() error {
	if c.conn == nil {
		return nil
	}

	return c.conn.Close()
}

// Send передаёт серверу данные из входного потока.
func (c *client) Send() error {
	if c.conn == nil {
		return net.ErrClosed
	}

	_, err := io.Copy(c.conn, c.in)

	return err
}

// Receive записывает данные от сервера в выходной поток.
func (c *client) Receive() error {
	if c.conn == nil {
		return net.ErrClosed
	}

	_, err := io.Copy(c.out, c.conn)

	return err
}
