package maat

import (
	"fmt"
	"slices"
)

// Expand each adjacent pair into ordinary statements in traversal order.
func (p *parser) procession(t token, order []register) (Program, error) {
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
		pass = append(pass, statement{op: whilePositive, target: swaps, body: Program{{op: decrement, target: swaps}}})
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
			pair = append(pair, statement{op: swap, target: front, other: rear})
			if repeat {
				pair = append(pair, statement{op: add, target: swaps, amount: 1})
			}
		case vAddToRear:
			pair = append(pair, statement{op: add, target: rear, other: front})
		case vSpeakFront:
			pair = append(pair, statement{op: printUnary, target: front})
		case vSpeakRear:
			pair = append(pair, statement{op: printUnary, target: rear})
		}
		if guarded {
			if condition == vRearHeavy {
				front, rear = rear, front
			}
			pass = append(pass, statement{op: ifGreater, target: front, other: rear, body: pair})
		} else {
			pass = append(pass, pair...)
		}
	}
	if !repeat {
		return pass, nil
	}
	// Enter once. Continue only if this pass performed a swap.
	return Program{{op: add, target: swaps, amount: 1}, {op: whilePositive, target: swaps, body: pass}}, nil
}
