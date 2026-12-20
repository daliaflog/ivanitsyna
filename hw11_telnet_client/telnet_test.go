package main

import (
	"bytes"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTelnetClient(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		l, err := net.Listen("tcp", "127.0.0.1:")
		require.NoError(t, err)
		defer func() { require.NoError(t, l.Close()) }()

		var wg sync.WaitGroup
		wg.Add(2)

		go func() {
			defer wg.Done()

			in := &bytes.Buffer{}
			out := &bytes.Buffer{}

			timeout, err := time.ParseDuration("10s")
			require.NoError(t, err)

			client := NewTelnetClient(l.Addr().String(), timeout, io.NopCloser(in), out)
			require.NoError(t, client.Connect())
			defer func() { require.NoError(t, client.Close()) }()

			in.WriteString("hello\n")
			err = client.Send()
			require.NoError(t, err)

			err = client.Receive()
			require.NoError(t, err)
			require.Equal(t, "world\n", out.String())
		}()

		go func() {
			defer wg.Done()

			conn, err := l.Accept()
			require.NoError(t, err)
			require.NotNil(t, conn)
			defer func() { require.NoError(t, conn.Close()) }()

			request := make([]byte, 1024)
			n, err := conn.Read(request)
			require.NoError(t, err)
			require.Equal(t, "hello\n", string(request)[:n])

			n, err = conn.Write([]byte("world\n"))
			require.NoError(t, err)
			require.NotEqual(t, 0, n)
		}()

		wg.Wait()
	})
}

func TestDisconnected(t *testing.T) {
	c := NewTelnetClient("invalid", time.Second, io.NopCloser(&bytes.Buffer{}), io.Discard)

	require.Error(t, c.Connect())
	require.ErrorIs(t, c.Send(), net.ErrClosed)
	require.ErrorIs(t, c.Receive(), net.ErrClosed)
	require.NoError(t, c.Close())
}

func TestBinaryStream(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()

	payload := bytes.Repeat([]byte{0, 255, 1}, 20000)
	var output bytes.Buffer

	c := client{conn: a, in: io.NopCloser(bytes.NewReader(payload)), out: &output}
	done := make(chan error, 1)
	go func() { done <- c.Send() }()

	got := make([]byte, len(payload))
	_, err := io.ReadFull(b, got)

	require.NoError(t, err)
	require.NoError(t, <-done)
	require.Equal(t, payload, got)
	require.NoError(t, b.Close())
	require.NoError(t, c.Receive())
}
