package maat

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
	"strings"

	"maat/internal/maat/compiler"
)

type rule struct {
	answer   compiler.Answer
	numeral  *big.Int
	likeness *phrase
	written  *phrase
}

func Interpret(program Program, input io.Reader, output io.Writer) error {
	pending := schedule{waiting: make(map[string]map[*promise]struct{})}
	var openingDue *big.Int
	nextOpening := 0
	if len(program.Opening) != 0 {
		openingDue = new(big.Int)
		nextOpening = 1
		pending.add(&promise{due: openingDue, made: openingDue, action: compiler.Action{Kind: compiler.Speak, Names: program.Opening[0].Names}})
	}

	var rules []rule
	var phrases []*phrase
	for _, stanza := range program.Stanzas {
		likeness := newPhrase(stanza.Likeness.Phrase)
		if likeness != nil {
			phrases = append(phrases, likeness)
		}
		for _, answer := range stanza.Answers {
			var written *phrase
			if answer.Action.Kind == compiler.WritePhrase {
				written = newPhrase(answer.Action.Names)
				phrases = append(phrases, written)
			}
			rules = append(rules, rule{answer, stanza.Likeness.Numeral, likeness, written})
		}
	}
	words := bufio.NewScanner(input)
	words.Split(bufio.ScanWords)
	// Grow the buffer as a word needs, without a practical limit on a word or the whitespace before it.
	words.Buffer(make([]byte, 4096), int(^uint(0)>>1))
	listener := listener{scanner: words}
	names := make(map[string]bool)
	for pending.queue.Len() != 0 {
		now := pending.queue[0].due
		clear(names)
		if err := deliver(&pending, now, names, output); err != nil {
			return err
		}
		if openingDue != nil && openingDue.Cmp(now) == 0 {
			openingDue = nil
			if nextOpening < len(program.Opening) {
				chord := program.Opening[nextOpening]
				nextOpening++
				due := new(big.Int).Add(now, nextBreath)
				if chord.Silence != nil {
					due.Add(due, chord.Silence)
				}
				openingDue = due
				pending.add(&promise{due: due, made: now, action: compiler.Action{Kind: compiler.Speak, Names: chord.Names}})
			}
		}
		if len(names) == 0 {
			continue
		}
		pending.breakPromises(names)
		for _, phrase := range phrases {
			phrase.hear(now, names)
		}
		for order, rule := range rules {
			p, err := rule.promise(now, order, names, &listener)
			if err != nil {
				return err
			}
			if p != nil {
				pending.add(p)
			}
		}
	}
	return nil
}

func deliver(pending *schedule, now *big.Int, names map[string]bool, output io.Writer) error {
	var line strings.Builder
	for len(pending.queue) != 0 && pending.queue[0].due.Cmp(now) == 0 {
		p := pending.queue[0]
		pending.remove(p)
		if p.action.Kind == compiler.Speak {
			for _, name := range p.action.Names {
				names[name.Text] = true
			}
			continue
		}
		if line.Len() != 0 {
			line.WriteByte(' ')
		}
		if p.action.Kind == compiler.WriteSigns {
			line.WriteString(p.action.Signs)
		} else {
			line.WriteString(compiler.FormatNumeral(p.value))
		}
	}
	// Write before any answer in this breath can wait for the listener.
	if line.Len() != 0 {
		line.WriteByte('\n')
		if _, err := io.WriteString(output, line.String()); err != nil {
			return fmt.Errorf("Thoth cannot write: %w", err)
		}
	}
	return nil
}

func (r rule) promise(now *big.Int, order int, names map[string]bool, input *listener) (*promise, error) {
	for _, name := range r.answer.Call {
		if !names[name.Text] {
			return nil, nil
		}
	}
	for _, name := range r.answer.Absent {
		if names[name.Text] {
			return nil, nil
		}
	}
	var value *big.Int
	if r.written != nil {
		value = r.written.silence()
		if value == nil {
			return nil, nil
		}
	}
	gap := r.numeral
	if r.likeness != nil {
		gap = r.likeness.silence()
	} else if gap == nil {
		var err error
		gap, err = input.hear()
		if err != nil {
			return nil, r.answer.Pos.Errorf("%v", err)
		}
	}
	if gap == nil {
		return nil, nil
	}
	if r.answer.Action.Kind == compiler.WriteSilence {
		value = gap
	}
	due := new(big.Int).Add(now, gap)
	due.Add(due, nextBreath)
	return &promise{due: due, made: now, order: order, action: r.answer.Action, absent: r.answer.Absent, value: value}, nil
}

type listener struct {
	scanner *bufio.Scanner
}

func (l *listener) hear() (*big.Int, error) {
	if !l.scanner.Scan() {
		if err := l.scanner.Err(); err != nil {
			return nil, fmt.Errorf("cannot hear a number: %w", err)
		}
		return nil, nil
	}
	word := l.scanner.Text()
	if strings.IndexFunc(word, func(r rune) bool { return r < '0' || r > '9' }) < 0 {
		n, _ := new(big.Int).SetString(word, 10)
		return n, nil
	}
	if n, ok := compiler.ParseNumeral(word); ok {
		return n, nil
	}
	return nil, fmt.Errorf("expected a decimal number or a canonical numeral, heard %q", word)
}
