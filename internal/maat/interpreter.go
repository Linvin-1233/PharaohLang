package maat

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
)

type registers [swaps + 1]*big.Int

// A countdown is safe to fold only when the addend is constant throughout.
func (r *registers) countdown(counter register, body Program) bool {
	if len(body) < 1 || len(body) > 2 {
		return false
	}
	dec := body[0]
	var inc statement
	if len(body) == 2 {
		inc = body[1]
		if inc.op == decrement {
			dec, inc = inc, dec
		}
	}
	if dec.op != decrement || dec.target != counter {
		return false
	}
	if len(body) == 2 {
		if inc.op != add || inc.target == counter || inc.other == counter || inc.other == inc.target {
			return false
		}
		step := big.NewInt(inc.amount)
		if inc.other != 0 {
			step = r[inc.other]
		}
		var total big.Int
		total.Mul(r[counter], step)
		r[inc.target].Add(r[inc.target], &total)
	}
	r[counter].SetInt64(0)
	return true
}

func Interpret(program Program, input io.Reader, output io.Writer) (err error) {
	// Keep using existing caller buffers even when the pooled buffer is larger.
	out, _ := output.(*bufio.Writer)
	pooled := out == nil || out.Size() < minOutputSize
	if pooled {
		out = outputBuffers.Get().(*bufio.Writer)
		out.Reset(output)
	}
	var in numberReader
	defer func() {
		if in.reader != nil {
			in.release()
		}
		if flushErr := out.Flush(); err == nil {
			err = flushErr
		}
		if pooled {
			out.Reset(io.Discard)
			outputBuffers.Put(out)
		}
	}()
	// Keep the values together and swap pointers, never copies of big.Int.
	var values [swaps + 1]big.Int
	var regs registers
	for i := range regs {
		regs[i] = &values[i]
	}
	one := big.NewInt(1)
	var bits tape

	type frame struct {
		body  Program
		index int
	}
	// Shallow programs need no heap growth. append still supports deep loops.
	parents := make([]frame, 0, 8)
	current := frame{body: program}
	for {
		if current.index == len(current.body) {
			if len(parents) == 0 {
				return nil
			}
			current = parents[len(parents)-1]
			parents = parents[:len(parents)-1]
			continue
		}

		s := &current.body[current.index]
		current.index++
		a, b := regs[s.target], regs[s.other]
		switch s.op {
		case readInteger:
			if in.reader == nil {
				in = newNumberReader(interactiveReader{input, out})
			}
			if err := in.readNumber(a, s.line); err != nil {
				return err
			}
		case writeInteger:
			if err := writeNumber(out, a); err != nil {
				return err
			}
		case printUnary:
			if err := writeUnary(out, a); err != nil {
				return err
			}
		case add:
			if s.other == 0 {
				a.Add(a, big.NewInt(s.amount))
			} else {
				a.Add(a, b)
			}
		case decrement:
			if a.Sign() > 0 {
				a.Sub(a, one)
			}
		case swap:
			regs[s.target], regs[s.other] = b, a
		case assertAtMost:
			if a.Cmp(b) > 0 {
				return fmt.Errorf("%d:1 Broken oath, %s outweighs %s", s.line, names[s.target], names[s.other])
			}
		case ifGreater:
			if a.Cmp(b) > 0 {
				parents = append(parents, current)
				current = frame{body: s.body}
			}
		case whilePositive:
			if a.Sign() > 0 && !regs.countdown(s.target, s.body) {
				current.index--
				parents = append(parents, current)
				current = frame{body: s.body}
			}
		case left:
			bits.move(-1)
		case right:
			bits.move(1)
		case flip:
			bits.flip()
		case emit:
			sign := "𓂜"
			if bits.isSet() {
				sign = "𓏺"
			}
			if _, err := out.WriteString(sign); err != nil {
				return err
			}
		case loop:
			if bits.isSet() {
				current.index--
				parents = append(parents, current)
				current = frame{body: s.body}
			}
		}
	}
}
