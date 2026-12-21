package maat

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/big"
	"strconv"
	"strings"
	"sync"
)

const minOutputSize = 1024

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
func (r *numberReader) refill() error {
	// pos counts only bytes previously returned by Peek, so Discard cannot block.
	r.reader.Discard(r.pos)
	r.pos = 0
	r.block = nil
	if _, err := r.reader.Peek(1); err != nil {
		return err
	}
	r.block, _ = r.reader.Peek(r.reader.Buffered())
	return nil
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
