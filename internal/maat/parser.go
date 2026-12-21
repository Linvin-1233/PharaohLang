package maat

import (
	"fmt"
	"slices"
)

type parser struct {
	tokens []token
	index  int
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
		case vOpen, vRepeat, vWeigh:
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
		case vPure, vFourfold, vOath, eof:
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
	order := make([]register, 0, swaps-1)
	var scratch [32]int
	sizes := blockSizes(tokens[p.index:], scratch[:])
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
		body = append(body, statement{op: add, target: t.god, amount: t.amount})
	}

	type block struct {
		parent Program
		opener statement
	}
	stack := make([]block, 0, 8)
	for {
		t := p.peek()
		if t.kind == vPure || t.kind == vFourfold || t.kind == eof || (registers && t.kind == vOath) {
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
					body = append(body, statement{op: printUnary, target: id})
				}
				continue
			}
		}
		if registers != (t.god != 0 && t.kind != vRange && t.kind != vOfferings) {
			if registers {
				return nil, fmt.Errorf("%d:1 Expected a register verse", t.line)
			}
			return nil, fmt.Errorf("%d:1 Expected the invocation %s before register verses", t.line, spelling[vNames])
		}

		s := statement{line: t.line, target: t.god, other: t.other, amount: t.amount}
		switch t.kind {
		case vOpen, vRepeat, vWeigh:
			s.op = loop
			if t.kind == vRepeat {
				s.op = whilePositive
			}
			if t.kind == vWeigh {
				s.op = ifGreater
			}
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
			if t.kind == vEnd && t.god != s.target {
				return nil, fmt.Errorf("%d:1 Expected blessing for %s from line %d", t.line, names[s.target], s.line)
			}
			s.body = body
			body = parent.parent
		case vGift:
			s.op = add
		case vListen:
			s.op = readInteger
		case vRecord:
			s.op = writeInteger
		case vTake:
			s.op = decrement
		case vSpeak:
			s.op = printUnary
		case vExchange:
			s.op = swap
		case vDeny:
			s.op = assertAtMost
		case vLeft:
			s.op = left
		case vRight:
			s.op = right
		case vFlip:
			s.op = flip
		case vEmit:
			s.op = emit
		default:
			return nil, fmt.Errorf("%d:1 Expected a denial or the purity refrain", t.line)
		}
		body = append(body, s)
	}
	if len(stack) > 0 {
		s := stack[len(stack)-1].opener
		if s.target != 0 {
			return nil, fmt.Errorf("%d:1 Missing blessing for %s", s.line, names[s.target])
		}
		return nil, fmt.Errorf("%d:1 Unclosed denial, expected %s", s.line, spelling[vClose])
	}
	if len(body) == 0 {
		required := "denial"
		if registers {
			required = "register verse"
		}
		return nil, fmt.Errorf("%d:1 Expected at least one %s", p.peek().line, required)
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
	return body, nil
}
