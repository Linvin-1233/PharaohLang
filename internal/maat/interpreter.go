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
	feather     compiler.Feather
	numeral     *big.Int
	heartPhrase *phrase
	written     *phrase
}

func Interpret(program Program, input io.Reader, output io.Writer) error {
	pending := schedule{waiting: make(map[string]map[*weighing]struct{})}
	var recitationDue *big.Int
	recitation := program.Recitation
	if len(recitation) != 0 {
		recitationDue = new(big.Int)
	}

	var rules []rule
	var phrases []*phrase
	for _, stanza := range program.Stanzas {
		heartPhrase := newPhrase(stanza.Heart.Phrase)
		if heartPhrase != nil {
			phrases = append(phrases, heartPhrase)
		}
		for _, feather := range stanza.Feathers {
			var written *phrase
			if feather.Answer.Kind == compiler.WritePhrase {
				written = newPhrase(feather.Answer.Names)
				phrases = append(phrases, written)
			}
			rules = append(rules, rule{feather, stanza.Heart.Numeral, heartPhrase, written})
		}
	}
	words := bufio.NewScanner(input)
	words.Split(bufio.ScanWords)
	// Grow the buffer as a word needs, without a practical limit on a word or the whitespace before it.
	words.Buffer(make([]byte, 4096), int(^uint(0)>>1))
	listener := listener{scanner: words}
	names := make(map[string]bool)
	for recitationDue != nil || pending.queue.Len() != 0 {
		now := recitationDue
		if pending.queue.Len() != 0 && (now == nil || pending.queue[0].due.Cmp(now) < 0) {
			now = pending.queue[0].due
		}
		clear(names)
		if err := deliver(&pending, now, names, output); err != nil {
			return err
		}
		if now == recitationDue {
			for _, name := range recitation[0].Names {
				names[name.Text] = true
			}
			recitation = recitation[1:]
			recitationDue = nil
			if len(recitation) != 0 {
				recitationDue = new(big.Int).Add(now, nextBreath)
				if gap := recitation[0].Silence; gap != nil {
					recitationDue.Add(recitationDue, gap)
				}
			}
		}
		if len(names) == 0 {
			continue
		}
		pending.applyDenials(names)
		for _, phrase := range phrases {
			phrase.hear(now, names)
		}
		for order, rule := range rules {
			weighing, err := rule.startWeighing(now, order, names, &listener)
			if err != nil {
				return err
			}
			if weighing != nil {
				pending.add(weighing)
			}
		}
	}
	return nil
}

func deliver(pending *schedule, now *big.Int, names map[string]bool, output io.Writer) error {
	var line strings.Builder
	for len(pending.queue) != 0 && pending.queue[0].due.Cmp(now) == 0 {
		w := pending.queue[0]
		pending.remove(w)
		if w.answer.Kind == compiler.Speak {
			for _, name := range w.answer.Names {
				names[name.Text] = true
			}
			continue
		}
		if line.Len() != 0 {
			line.WriteByte(' ')
		}
		if w.answer.Kind == compiler.WriteSigns {
			line.WriteString(w.answer.Signs)
		} else {
			line.WriteString(compiler.FormatNumeral(w.value))
		}
	}
	// Write before any feather in this breath can wait for the listener.
	if line.Len() != 0 {
		line.WriteByte('\n')
		if _, err := io.WriteString(output, line.String()); err != nil {
			return fmt.Errorf("Thoth cannot write: %w", err)
		}
	}
	return nil
}

func (r rule) startWeighing(now *big.Int, order int, names map[string]bool, input *listener) (*weighing, error) {
	for _, name := range r.feather.Call {
		if !names[name.Text] {
			return nil, nil
		}
	}
	for _, name := range r.feather.Denied {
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
	if r.heartPhrase != nil {
		gap = r.heartPhrase.silence()
	} else if gap == nil {
		var err error
		gap, err = input.hear()
		if err != nil {
			return nil, r.feather.Pos.Errorf("%v", err)
		}
	}
	if gap == nil {
		return nil, nil
	}
	if r.feather.Answer.Kind == compiler.WriteSilence {
		value = gap
	}
	due := new(big.Int).Add(now, gap)
	due.Add(due, nextBreath)
	return &weighing{due: due, began: now, order: order, answer: r.feather.Answer, denied: r.feather.Denied, value: value}, nil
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
