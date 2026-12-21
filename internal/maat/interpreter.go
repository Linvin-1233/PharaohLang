package maat

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
	"strings"
	"unicode"

	"maat/internal/maat/compiler"
)

type registers [compiler.SwapCounter + 1]*big.Int

// A countdown is safe to fold only when the addend is constant throughout.
func (r *registers) countdown(counter compiler.Register, body Program) bool {
	if len(body) < 1 || len(body) > 2 {
		return false
	}
	dec := body[0]
	var inc compiler.Statement
	if len(body) == 2 {
		inc = body[1]
		if inc.Op == compiler.Decrement {
			dec, inc = inc, dec
		}
	}
	if dec.Op != compiler.Decrement || dec.Target != counter {
		return false
	}
	if len(body) == 2 {
		if inc.Op != compiler.Add || inc.Target == counter || inc.Other == counter || inc.Other == inc.Target {
			return false
		}
		step := big.NewInt(inc.Amount)
		if inc.Other != 0 {
			step = r[inc.Other]
		}
		var total big.Int
		total.Mul(r[counter], step)
		r[inc.Target].Add(r[inc.Target], &total)
	}
	r[counter].SetInt64(0)
	return true
}

func Interpret(program Program, input io.Reader, output io.Writer) error {
	if len(program) > 0 && program[0].Op == compiler.TestSubject {
		return runSuite(program, output)
	}
	if len(program) > 0 && program[0].Op == compiler.ServeTCP {
		host := socketHost{port: program[0].Amount, body: program[1:]}
		return host.serve(program[0].Body, output)
	}
	return executeProgram(program, input, output, 0)
}

func executeProgram(program Program, input io.Reader, output io.Writer, budget int64) error {
	return runProgram(program, input, output, budget, nil)
}

func runProgram(program Program, input io.Reader, output io.Writer, budget int64, host *socketHost) (err error) {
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
	var values [compiler.SwapCounter + 1]big.Int
	var regs registers
	for i := range regs {
		regs[i] = &values[i]
	}
	var texts [compiler.SwapCounter]string
	var steps int64
	one := big.NewInt(1)
	var bits tape

	type frame struct {
		body  Program
		index int
		name  string // Only the outer frame of a called file has a name.
	}
	// Shallow programs need no heap growth. append still supports deep loops.
	parents := make([]frame, 0, 8)
	current := frame{body: program}
	leaveBlocks := func() {
		for current.name == "" && len(parents) > 0 {
			current = parents[len(parents)-1]
			parents = parents[:len(parents)-1]
		}
	}
	defer func() {
		if err != nil {
			leaveBlocks()
			if current.name != "" {
				err = fmt.Errorf("%s.maat: %w", current.name, err)
			}
		}
	}()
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
		if budget > 0 {
			steps++
			if steps > budget {
				return fmt.Errorf("%d:1 Instruction limit exceeded", s.Line)
			}
		}
		current.index++
		a, b := regs[s.Target], regs[s.Other]
		switch s.Op {
		case compiler.Call:
			if s.Body == nil {
				return fmt.Errorf("%d:1 Use CompileFile to resolve %s.maat", s.Line, s.Text)
			}
			parents = append(parents, current)
			current = frame{body: s.Body, name: s.Text}
		case compiler.BindStream, compiler.AcceptStream, compiler.SetDeadline, compiler.DispatchStream, compiler.ReleaseStream:
			if host == nil {
				return fmt.Errorf("%d:1 Socket operation requires a listener", s.Line)
			}
			switch s.Op {
			case compiler.BindStream:
				texts[s.Target], err = host.bind()
			case compiler.AcceptStream:
				if err = out.Flush(); err == nil {
					err = host.accept(a)
				}
			case compiler.SetDeadline:
				err = host.deadline(a)
			case compiler.DispatchStream:
				err = host.dispatch(a, b)
			case compiler.ReleaseStream:
				host.release()
			}
			if err != nil {
				return fmt.Errorf("%d:1 %w", s.Line, err)
			}
		case compiler.ReadInteger, compiler.ReadBytes, compiler.ReadLine:
			if in.reader == nil {
				in = newNumberReader(interactiveReader{input, out})
			}
			if s.Op == compiler.ReadInteger {
				if err := in.readNumber(a, s.Line); err != nil {
					return err
				}
				continue
			}
			var count *big.Int
			if s.Op == compiler.ReadBytes {
				count = b
			}
			value, err := in.readText(count)
			if err != nil {
				return fmt.Errorf("%d:1 Cannot read text: %w", s.Line, err)
			}
			texts[s.Target] = value
		case compiler.WriteLiteral, compiler.WriteText:
			value := s.Text
			if s.Op == compiler.WriteText {
				value = texts[s.Target]
			}
			if _, err := out.WriteString(value); err != nil {
				return err
			}
		case compiler.SplitText:
			value := texts[s.Target]
			if s.Text != "" {
				texts[s.Other], texts[s.Target], _ = strings.Cut(value, s.Text)
			} else {
				value = strings.TrimSpace(value)
				i := strings.IndexFunc(value, unicode.IsSpace)
				if i < 0 {
					i = len(value)
				}
				texts[s.Other], texts[s.Target] = value[:i], strings.TrimSpace(value[i:])
			}
		case compiler.LowerText:
			texts[s.Target] = strings.ToLower(texts[s.Target])
		case compiler.TrimText:
			texts[s.Target] = strings.TrimSpace(texts[s.Target])
		case compiler.Stop:
			// Leave all blocks in this file, preserving the caller's frame.
			leaveBlocks()
			current.index = len(current.body)
		case compiler.WriteInteger:
			if err := writeNumber(out, a); err != nil {
				return err
			}
		case compiler.PrintUnary:
			if err := writeUnary(out, a); err != nil {
				return err
			}
		case compiler.Add:
			if s.Other == 0 {
				a.Add(a, big.NewInt(s.Amount))
			} else {
				a.Add(a, b)
			}
		case compiler.Decrement:
			if a.Sign() > 0 {
				a.Sub(a, one)
			}
		case compiler.Swap:
			regs[s.Target], regs[s.Other] = b, a
		case compiler.AssertAtMost:
			if a.Cmp(b) > 0 {
				return fmt.Errorf("%d:1 Broken oath, %s outweighs %s", s.Line, s.Target, s.Other)
			}
		case compiler.IfGreater, compiler.IfEqual, compiler.IfDifferent, compiler.IfPrefix, compiler.IfInvalidNumber:
			var enter bool
			switch s.Op {
			case compiler.IfGreater:
				enter = a.Cmp(b) > 0
			case compiler.IfEqual:
				enter = texts[s.Target] == s.Text
			case compiler.IfDifferent:
				enter = texts[s.Target] != s.Text
			case compiler.IfPrefix:
				texts[s.Target], enter = strings.CutPrefix(texts[s.Target], s.Text)
			case compiler.IfInvalidNumber:
				value := texts[s.Target]
				enter = len(value) == 0 || int64(len(value)) > s.Amount || strings.Trim(value, "0123456789") != ""
				if !enter {
					b.SetString(value, 10)
				}
			}
			if enter {
				parents = append(parents, current)
				current = frame{body: s.Body}
			}
		case compiler.WhilePositive:
			// Count every loop iteration when execution is bounded.
			if a.Sign() > 0 && (budget > 0 || !regs.countdown(s.Target, s.Body)) {
				current.index--
				parents = append(parents, current)
				current = frame{body: s.Body}
			}
		case compiler.Left:
			bits.move(-1)
		case compiler.Right:
			bits.move(1)
		case compiler.Flip:
			bits.flip()
		case compiler.Emit:
			sign := "𓂜"
			if bits.isSet() {
				sign = "𓏺"
			}
			if _, err := out.WriteString(sign); err != nil {
				return err
			}
		case compiler.Loop:
			if bits.isSet() {
				current.index--
				parents = append(parents, current)
				current = frame{body: s.Body}
			}
		}
	}
}
