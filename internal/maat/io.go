package maat

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const minOutputSize = 1024

type streamWriter struct {
	w         io.Writer
	remaining int64
}

func (s *streamWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > s.remaining {
		return 0, io.ErrShortWrite
	}
	n, err := s.w.Write(p)
	s.remaining -= int64(n)
	return n, err
}

// Each execution borrows its own buffers and detaches the streams on return.
var inputBuffers = sync.Pool{
	New: func() any { return bufio.NewReaderSize(nil, 64*1024) },
}

var outputBuffers = sync.Pool{
	New: func() any { return bufio.NewWriterSize(io.Discard, 8*1024) },
}

// Flush previous output before an input refill can block.
type interactiveReader struct {
	in  io.Reader
	out *bufio.Writer
}

func (r interactiveReader) Read(b []byte) (int, error) {
	if err := r.out.Flush(); err != nil {
		return 0, err
	}
	return r.in.Read(b)
}

type numberReader struct {
	reader *bufio.Reader
	block  []byte
	pos    int
}

func newNumberReader(input io.Reader) numberReader {
	reader := inputBuffers.Get().(*bufio.Reader)
	reader.Reset(input)
	return numberReader{reader: reader}
}

func (r *numberReader) release() {
	r.reader.Reset(nil)
	inputBuffers.Put(r.reader)
}

// Keep the peeked bytes until all have been consumed. Peek(1) allows a
// short interactive read to return without waiting for a full buffer.
func (r *numberReader) discardRead() {
	// pos counts only bytes previously returned by Peek, so Discard cannot block.
	r.reader.Discard(r.pos)
	r.pos = 0
	r.block = nil
}

func (r *numberReader) refill() error {
	r.discardRead()
	if _, err := r.reader.Peek(1); err != nil {
		return err
	}
	r.block, _ = r.reader.Peek(r.reader.Buffered())
	return nil
}

func (r *numberReader) readText(count *big.Int) (string, error) {
	r.discardRead()
	if count == nil {
		line, err := r.reader.ReadSlice('\n')
		return string(line), err
	}
	if !count.IsInt64() || count.Int64() > int64(r.reader.Size()) {
		return "", bufio.ErrBufferFull
	}
	buf := make([]byte, count.Int64())
	_, err := io.ReadFull(r.reader, buf)
	return string(buf), err
}

func (r *numberReader) readNumber(dst *big.Int, line int) error {
	// Each group of 18 digits and its decimal scale fit in an int64.
	const base = 1e18
	var group int64
	scale := int64(1)
	wide := false
	commit := func() {
		if !wide {
			dst.SetInt64(group)
			wide = true
			return
		}
		dst.Mul(dst, big.NewInt(scale))
		dst.Add(dst, big.NewInt(group))
	}
	for {
		if r.pos == len(r.block) {
			if err := r.refill(); err == io.EOF {
				break
			} else if err != nil {
				return err
			}
		}
		b := r.block[r.pos]
		r.pos++
		if b >= '0' && b <= '9' {
			if scale == base {
				commit()
				group, scale = 0, 1
			}
			group = group*10 + int64(b-'0')
			scale *= 10
			continue
		}
		if b == ' ' || (b >= '\t' && b <= '\r') {
			if scale > 1 {
				break
			}
			continue
		}
		return errors.New("Expected a nonnegative decimal integer on stdin")
	}
	if scale == 1 {
		return fmt.Errorf("%d:1 Missing input integer", line)
	}
	commit()
	return nil
}

func writeNumber(out *bufio.Writer, value *big.Int) error {
	// Reserve room for a uint64 and a newline directly in the writer.
	if out.Available() < 21 {
		if err := out.Flush(); err != nil {
			return err
		}
	}
	buf := out.AvailableBuffer()
	if value.IsUint64() {
		buf = strconv.AppendUint(buf, value.Uint64(), 10)
	} else {
		buf = value.Append(buf, 10)
	}
	_, err := out.Write(append(buf, '\n'))
	return err
}

const batchSize = 4096

var strokes = strings.Repeat("𓏺", batchSize)

func writeUnary(out *bufio.Writer, value *big.Int) error {
	batch := big.NewInt(batchSize)
	// Subtract into scratch only for full batches. Small values stay in place.
	var remaining big.Int
	for value.Cmp(batch) >= 0 {
		if _, err := out.WriteString(strokes); err != nil {
			return err
		}
		value = remaining.Sub(value, batch)
	}
	if _, err := out.WriteString(strokes[:int(value.Int64())*len("𓏺")]); err != nil {
		return err
	}
	_, err := out.WriteString("𓂜")
	return err
}

// Only the listener program owns pending. Dispatch transfers ownership to
// a worker, which shares no registers or buffers with the listener.
type socketHost struct {
	port     int64
	listener net.Listener
	body     Program
	pending  net.Conn
	active   atomic.Int64
}

func (h *socketHost) serve(listenerProgram Program, output io.Writer) error {
	if listenerProgram == nil {
		return errors.New("TCP services need a source file to resolve the listener")
	}
	if h.listener == nil {
		defer func() {
			if h.listener != nil {
				h.listener.Close()
			}
		}()
	}
	defer h.release()
	return runProgram(listenerProgram, strings.NewReader(""), output, 0, h)
}

func (h *socketHost) bind() (string, error) {
	// A suite supplies a listener already bound to an ephemeral port.
	if h.listener == nil {
		listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", h.port))
		if err != nil {
			return "", err
		}
		h.listener = listener
	}
	return h.listener.Addr().String(), nil
}

func (h *socketHost) release() {
	if h.pending != nil {
		h.pending.Close()
		h.pending = nil
	}
}

func (h *socketHost) accept(active *big.Int) error {
	if h.listener == nil || h.pending != nil {
		return errors.New("Listener not ready to accept")
	}
	conn, err := h.listener.Accept()
	if err != nil {
		return err
	}
	h.pending = conn
	active.SetInt64(h.active.Load())
	return nil
}

func (h *socketHost) deadline(seconds *big.Int) error {
	if h.pending == nil || !seconds.IsInt64() || seconds.Sign() <= 0 || seconds.Int64() > int64((1<<63-1)/time.Second) {
		return errors.New("Invalid socket deadline")
	}
	if err := h.pending.SetDeadline(time.Now().Add(time.Duration(seconds.Int64()) * time.Second)); err != nil {
		h.release()
	}
	return nil
}

func (h *socketHost) dispatch(limit, steps *big.Int) error {
	if h.pending == nil {
		return nil // Setting the deadline failed for this connection.
	}
	if !limit.IsInt64() || !steps.IsInt64() || limit.Sign() <= 0 || steps.Sign() <= 0 {
		return errors.New("Invalid stream limits")
	}
	conn := h.pending
	h.pending = nil
	h.active.Add(1)
	go h.run(conn, limit.Int64(), steps.Int64())
	return nil
}

func (h *socketHost) run(conn net.Conn, limit, steps int64) {
	defer h.active.Add(-1)
	defer conn.Close()
	out := streamWriter{w: conn, remaining: limit}
	_ = executeProgram(h.body, io.LimitReader(conn, limit), &out, steps)
}
