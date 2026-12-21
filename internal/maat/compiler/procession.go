package compiler

import (
	"fmt"
	"slices"
)

// Expand each adjacent pair into ordinary statements in traversal order.
func (p *parser) procession(t token, order []Register) (Program, error) {
	first, last := slices.Index(order, t.god), slices.Index(order, t.other)
	if first < 0 || last < 0 {
		return nil, fmt.Errorf("%d:1 Both endpoints must appear in the opening offerings", t.line)
	}
	if !p.accept(vApproach) {
		return nil, fmt.Errorf("%d:1 Expected %s in the procession", p.peek().line, spelling[vApproach])
	}
	condition := p.peek().kind
	guarded := p.accept(vFrontHeavy) || p.accept(vRearHeavy)
	action := p.peek()
	switch action.kind {
	case vExchangePair, vAddToRear, vSpeakFront, vSpeakRear:
		p.index++
	default:
		return nil, fmt.Errorf("%d:1 Expected a paired action", action.line)
	}
	repeat := p.peek().kind == vAgain
	if repeat {
		if !guarded || action.kind != vExchangePair {
			return nil, fmt.Errorf("%d:1 Repetition requires a conditional exchange", p.peek().line)
		}
		p.index++
	}
	if !p.accept(vRest) {
		return nil, fmt.Errorf("%d:1 Expected %s in the procession", p.peek().line, spelling[vRest])
	}

	var pass Program
	if repeat {
		pass = append(pass, Statement{Op: WhilePositive, Target: SwapCounter, Body: Program{{Op: Decrement, Target: SwapCounter}}})
	}
	step := 1
	if last < first {
		step = -1
	}
	for i := first; i != last; i += step {
		front, rear := order[i], order[i+step]
		var pair Program
		switch action.kind {
		case vExchangePair:
			pair = append(pair, Statement{Op: Swap, Target: front, Other: rear})
			if repeat {
				pair = append(pair, Statement{Op: Add, Target: SwapCounter, Amount: 1})
			}
		case vAddToRear:
			pair = append(pair, Statement{Op: Add, Target: rear, Other: front})
		case vSpeakFront:
			pair = append(pair, Statement{Op: PrintUnary, Target: front})
		case vSpeakRear:
			pair = append(pair, Statement{Op: PrintUnary, Target: rear})
		}
		if guarded {
			if condition == vRearHeavy {
				front, rear = rear, front
			}
			pass = append(pass, Statement{Op: IfGreater, Target: front, Other: rear, Body: pair})
		} else {
			pass = append(pass, pair...)
		}
	}
	if !repeat {
		return pass, nil
	}
	// Enter once. Continue only if this pass performed a swap.
	return Program{{Op: Add, Target: SwapCounter, Amount: 1}, {Op: WhilePositive, Target: SwapCounter, Body: pass}}, nil
}
