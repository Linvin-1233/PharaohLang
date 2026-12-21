package compiler

import (
	"fmt"
	"slices"
)

type parser struct {
	tokens []token
	index  int
}

var blockOps = [...]Operation{
	vOpen: Loop, vRepeat: WhilePositive, vWeigh: IfGreater,
	vEqual: IfEqual, vDifferent: IfDifferent, vPrefix: IfPrefix, vInvalidNumber: IfInvalidNumber,
}

func (p *parser) peek() *token { return &p.tokens[p.index] }

func (p *parser) accept(kind verse) bool {
	if p.peek().kind != kind {
		return false
	}
	p.index++
	return true
}

func (p *parser) expect(kind verse, description string) error {
	if !p.accept(kind) {
		return fmt.Errorf("%d:1 Expected %s %s", p.peek().line, description, spelling[kind])
	}
	return nil
}

// Estimate the number of direct statements per block, in opening order.
// The parser still validates nesting. Expanding verses can grow their own
// slice without overwriting a sibling's statements.
func blockSizes(tokens []token, scratch []int) []int {
	sizes := append(scratch[:0], 0)
	parents := make([]int, 0, 8)
	current := 0
	for i := range tokens {
		switch tokens[i].kind {
		case vOpen, vRepeat, vWeigh, vEqual, vDifferent, vPrefix, vInvalidNumber:
			sizes[current]++
			parents = append(parents, current)
			current = len(sizes)
			sizes = append(sizes, 0)
		case vClose, vEnd:
			if len(parents) == 0 {
				return sizes
			}
			current = parents[len(parents)-1]
			parents = parents[:len(parents)-1]
		case vPure, vFourfold, vOath, vCase, vExpect, eof:
			return sizes
		default:
			sizes[current]++
		}
	}
	return sizes
}

func parse(tokens []token) (Program, error) {
	p := parser{tokens: tokens}
	if err := p.expect(vTitle, "the title of the hall"); err != nil {
		return nil, err
	}
	if err := p.expect(vSpeaker, "the recitation by Nu"); err != nil {
		return nil, err
	}
	if err := p.expect(vHail, "the greeting to the god"); err != nil {
		return nil, err
	}

	registers := p.accept(vNames)
	subject := p.peek()
	suite := registers && p.accept(vSubject)
	first := p.peek()
	listener := registers && p.accept(vServe)
	if listener && (first.amount < 1 || first.amount > 65535) {
		return nil, fmt.Errorf("%d:1 Expected a port from 1 to 65535", first.line)
	}
	if listener && !suite && first.text == "" {
		return nil, fmt.Errorf("%d:1 Expected a listener name after the port", first.line)
	}
	if listener && suite && first.text != "" {
		return nil, fmt.Errorf("%d:1 A test suite declares only the port", first.line)
	}
	var body Program
	var err error
	if suite {
		body, err = p.suite(*subject)
	} else {
		body, err = p.body(registers)
	}
	if err != nil {
		return nil, err
	}
	if registers {
		if err := p.expect(vOath, "the denial about the scales"); err != nil {
			return nil, err
		}
	}
	if !p.accept(vFourfold) {
		for i := 1; i <= 4; i++ {
			if !p.accept(vPure) {
				return nil, fmt.Errorf("%d:1 Expected purity refrain %d of 4 %s", p.peek().line, i, spelling[vPure])
			}
		}
	}
	if p.peek().kind != eof {
		return nil, fmt.Errorf("%d:1 Unexpected verse after the fourth purity refrain", p.peek().line)
	}
	if suite && listener {
		body[0].Amount = first.amount
	} else if listener {
		// The header links to a separate listener program. The remaining
		// statements form the handler and can also run on in-memory streams.
		header := Statement{Op: ServeTCP, Line: first.line, Amount: first.amount, Text: first.text}
		body = append(Program{header}, body...)
	}
	return body, nil
}

// A suite starts with its subject, followed by pairs of ordinary register
// programs. Each pair produces the input bytes and the expected output.
func (p *parser) suite(subject token) (Program, error) {
	program := Program{{Op: TestSubject, Line: subject.line, Text: subject.text}}
	for p.peek().kind == vCase {
		start := p.peek()
		p.index++
		if start.text == "" {
			return nil, fmt.Errorf("%d:1 Expected a case name", start.line)
		}
		input, err := p.body(true)
		if err != nil {
			return nil, err
		}
		check := p.peek()
		if err := p.expect(vExpect, "the output assertion"); err != nil {
			return nil, err
		}
		want, err := p.body(true)
		if err != nil {
			return nil, err
		}
		program = append(program,
			Statement{Op: CaseInput, Line: start.line, Text: start.text, Body: input},
			Statement{Op: ExpectOutput, Line: check.line, Body: want})
	}
	if len(program) == 1 {
		return nil, fmt.Errorf("%d:1 Expected a test case", p.peek().line)
	}
	return program, nil
}

func (p *parser) body(registers bool) (Program, error) {
	order := make([]Register, 0, SwapCounter-1)
	var scratch [32]int
	sizes := blockSizes(p.tokens[p.index:], scratch[:])
	total := 0
	for _, n := range sizes {
		total += n
	}
	storage := make(Program, total)
	nextBody := func() Program {
		n := sizes[0]
		sizes = sizes[1:]
		if n == 0 {
			return nil
		}
		body := storage[:0:n]
		storage = storage[n:]
		return body
	}
	body := nextBody()
	for registers && p.peek().kind == vOfferings {
		t := p.peek()
		p.index++
		if slices.Contains(order, t.god) {
			return nil, fmt.Errorf("%d:1 Duplicate deity %s in the opening offerings", t.line, names[t.god])
		}
		order = append(order, t.god)
		body = append(body, Statement{Op: Add, Target: t.god, Amount: t.amount})
	}

	type block struct {
		parent Program
		opener Statement
	}
	stack := make([]block, 0, 8)
	for {
		t := p.peek()
		if t.kind == vPure || t.kind == vFourfold || t.kind == eof ||
			(registers && (t.kind == vOath || t.kind == vCase || t.kind == vExpect)) {
			break
		}
		p.index++
		if registers {
			switch t.kind {
			case vOfferings:
				return nil, fmt.Errorf("%d:1 Opening offerings must precede all other register verses", t.line)
			case vRange:
				pass, err := p.procession(*t, order)
				if err != nil {
					return nil, err
				}
				body = append(body, pass...)
				continue
			case vReport:
				if len(order) == 0 {
					return nil, fmt.Errorf("%d:1 No opening offerings to proclaim", t.line)
				}
				for _, id := range order {
					body = append(body, Statement{Op: PrintUnary, Target: id})
				}
				continue
			}
		}
		isRegister := t.kind == vLiteral || t.kind == vStop || t.kind == vReleaseStream ||
			(t.god != 0 && t.kind != vRange && t.kind != vOfferings)
		if t.kind != vCall && registers != isRegister {
			if registers {
				return nil, fmt.Errorf("%d:1 Expected a register verse", t.line)
			}
			return nil, fmt.Errorf("%d:1 Expected the invocation %s before register verses", t.line, spelling[vNames])
		}

		s := Statement{Line: t.line, Target: t.god, Other: t.other, Amount: t.amount, Text: t.text}
		switch t.kind {
		case vOpen, vRepeat, vWeigh, vEqual, vDifferent, vPrefix, vInvalidNumber:
			s.Op = blockOps[t.kind]
			stack = append(stack, block{body, s})
			body = nextBody()
			continue
		case vEnd, vClose:
			if len(stack) == 0 {
				if t.kind == vEnd {
					return nil, fmt.Errorf("%d:1 Unmatched blessing", t.line)
				}
				return nil, fmt.Errorf("%d:1 Unmatched closing denial %s", t.line, spelling[vClose])
			}
			parent := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			s = parent.opener
			if t.kind == vEnd && t.god != s.Target {
				return nil, fmt.Errorf("%d:1 Expected blessing for %s from line %d", t.line, names[s.Target], s.Line)
			}
			s.Body = body
			body = parent.parent
		case vGift:
			s.Op = Add
		case vCall:
			s.Op = Call
		case vBindStream:
			s.Op = BindStream
		case vAcceptStream:
			s.Op = AcceptStream
		case vDeadline:
			s.Op = SetDeadline
		case vDispatchStream:
			s.Op = DispatchStream
		case vReleaseStream:
			s.Op = ReleaseStream
		case vListen:
			s.Op = ReadInteger
		case vLine:
			s.Op = ReadLine
		case vBytes:
			s.Op = ReadBytes
		case vLiteral:
			s.Op = WriteLiteral
		case vText:
			s.Op = WriteText
		case vLower:
			s.Op = LowerText
		case vTrim:
			s.Op = TrimText
		case vSplit:
			if t.god == t.other {
				return nil, fmt.Errorf("%d:1 Splitting requires two distinct names", t.line)
			}
			s.Op = SplitText
		case vStop:
			s.Op = Stop
		case vRecord:
			s.Op = WriteInteger
		case vTake:
			s.Op = Decrement
		case vSpeak:
			s.Op = PrintUnary
		case vExchange:
			s.Op = Swap
		case vDeny:
			s.Op = AssertAtMost
		case vLeft:
			s.Op = Left
		case vRight:
			s.Op = Right
		case vFlip:
			s.Op = Flip
		case vEmit:
			s.Op = Emit
		default:
			return nil, fmt.Errorf("%d:1 Expected a denial or the purity refrain", t.line)
		}
		body = append(body, s)
	}
	if len(stack) > 0 {
		s := stack[len(stack)-1].opener
		if s.Target != 0 {
			return nil, fmt.Errorf("%d:1 Missing blessing for %s", s.Line, names[s.Target])
		}
		return nil, fmt.Errorf("%d:1 Unclosed denial, expected %s", s.Line, spelling[vClose])
	}
	if len(body) == 0 {
		required := "denial"
		if registers {
			required = "register verse"
		}
		return nil, fmt.Errorf("%d:1 Expected at least one %s", p.peek().line, required)
	}
	return body, nil
}
