package maat

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"maat/internal/maat/compiler"
)

// Independent bounds for in-memory cases and the suite's TCP client.
const (
	streamLimit   = 1 << 20
	streamSteps   = 100000
	streamTimeout = 10 * time.Second
)

func render(program Program, input []byte) ([]byte, error) {
	var buf bytes.Buffer
	out := streamWriter{w: &buf, remaining: streamLimit}
	err := executeProgram(program, bytes.NewReader(input), &out, streamSteps)
	return buf.Bytes(), err
}

func exchangeTCP(addr string, input []byte) ([]byte, error) {
	conn, err := net.DialTimeout("tcp4", addr, streamTimeout)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(streamTimeout)); err != nil {
		return nil, err
	}
	if _, err := conn.Write(input); err != nil {
		return nil, err
	}
	if err := conn.(*net.TCPConn).CloseWrite(); err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(conn, streamLimit+1))
}

func checkCase(input, expected compiler.Statement, run func([]byte) ([]byte, error)) error {
	data, err := render(input.Body, nil)
	if err != nil {
		return fmt.Errorf("input: %w", err)
	}
	want, err := render(expected.Body, nil)
	if err != nil {
		return fmt.Errorf("expected output: %w", err)
	}
	got, err := run(data)
	if err != nil {
		return err
	}
	if !bytes.Equal(got, want) {
		i := 0
		for i < min(len(got), len(want)) && got[i] == want[i] {
			i++
		}
		return fmt.Errorf("line %d, byte %d: got %.64q, want %.64q", expected.Line, i+1, got[i:], want[i:])
	}
	return nil
}

func runSuite(program Program, out io.Writer) error {
	subject := program[0]
	if subject.Body == nil {
		return errors.New("Test suites need a source file to resolve the subject")
	}
	run := func(input []byte) ([]byte, error) { return render(subject.Body, input) }
	var listenerDone chan error
	if subject.Amount != 0 {
		// Check the declared port at compile time but never contact a live service.
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			return err
		}
		defer listener.Close()
		service := subject.Body
		host := socketHost{listener: listener, body: service[1:]}
		listenerDone = make(chan error, 1)
		go func() {
			listenerDone <- host.serve(service[0].Body, io.Discard)
			// A listener script can fail before accepting the first case.
			listener.Close()
		}()
		addr := listener.Addr().String()
		run = func(input []byte) ([]byte, error) { return exchangeTCP(addr, input) }
	}

	// Execute independent cases concurrently and report in source order.
	results := make([]error, len(program)/2)
	var wg sync.WaitGroup
	slots := make(chan struct{}, 16)
	for i := range results {
		slots <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			results[i] = checkCase(program[2*i+1], program[2*i+2], run)
		}()
	}
	wg.Wait()
	select {
	case err := <-listenerDone:
		if err != nil {
			return fmt.Errorf("%s.maat: %w", subject.Body[0].Text, err)
		}
	default:
	}
	failed := 0
	for i, err := range results {
		c := program[2*i+1]
		if err != nil {
			failed++
			if _, err := fmt.Fprintf(out, "FAIL %s (line %d): %v\n", c.Text, c.Line, err); err != nil {
				return err
			}
		} else if _, err := fmt.Fprintln(out, "PASS", c.Text); err != nil {
			return err
		}
	}
	if failed != 0 {
		return fmt.Errorf("%d of %d cases failed", failed, len(results))
	}
	_, err := fmt.Fprintf(out, "%d cases passed\n", len(results))
	return err
}
