package compiler

import (
	"math/big"
	"strings"
)

func parse(source string) (*Program, error) {
	var program Program
	var stanza *Stanza
	closed := false
	lineNumber := 1
	for ; source != ""; lineNumber++ {
		line, rest, newline := strings.Cut(source, "\n")
		source = rest
		if newline {
			line = strings.TrimSuffix(line, "\r")
		}
		tokens, err := lexLine(line, lineNumber)
		if err != nil {
			return nil, err
		}
		p := verse{tokens}
		start := p.current().pos
		switch {
		case closed:
			return nil, start.Errorf("nothing may follow the colophon")
		case len(program.Opening) == 0:
			program.Opening, err = p.opening()
		case p.take(openingWord):
			return nil, start.Errorf("the opening must be the first verse and cannot be repeated")
		case p.take(likeWord):
			if err := checkStanza(stanza); err != nil {
				return nil, err
			}
			var likeness Likeness
			likeness, err = p.likeness(start)
			program.Stanzas = append(program.Stanzas, Stanza{Likeness: likeness})
			stanza = &program.Stanzas[len(program.Stanzas)-1]
		case p.take(silenceWord):
			if stanza == nil {
				return nil, start.Errorf("an answer must follow its likeness without a blank line")
			}
			var answer Answer
			answer, err = p.answer(start)
			stanza.Answers = append(stanza.Answers, answer)
		case p.take(colophonWord):
			if p.current().kind != lineEnd {
				return nil, p.current().pos.Errorf("nothing may follow the colophon")
			}
			closed = true
			fallthrough
		case p.current().kind == lineEnd:
			err = checkStanza(stanza)
			stanza = nil
		default:
			return nil, start.Errorf("expected a likeness, an answer, or the colophon")
		}
		if err != nil {
			return nil, err
		}
		if p.current().kind != lineEnd {
			return nil, p.current().pos.Errorf("unexpected words at the end of the verse")
		}
	}
	if err := checkStanza(stanza); err != nil {
		return nil, err
	}
	if len(program.Opening) == 0 {
		return nil, Position{1, 1}.Errorf("expected the opening 𓄂𓏏𓂝𓅓 as the first verse")
	}
	if !closed {
		return nil, Position{lineNumber, 1}.Errorf("the poem is missing its colophon 𓇋𓅱𓆑𓊪𓅱")
	}
	return &program, nil
}

func checkStanza(stanza *Stanza) error {
	if stanza != nil && len(stanza.Answers) == 0 {
		return stanza.Likeness.Pos.Errorf("a likeness needs at least one answer")
	}
	return nil
}

type verse struct {
	tokens []token
}

func (p *verse) current() token { return p.tokens[0] }

func (p *verse) take(kind tokenKind) bool {
	if p.current().kind != kind {
		return false
	}
	p.tokens = p.tokens[1:]
	return true
}

func (p *verse) name() (Name, error) {
	tok := p.current()
	if !p.take(nameToken) {
		return Name{}, tok.pos.Errorf("expected a name in a cartouche")
	}
	return Name{tok.text, tok.pos}, nil
}

func (p *verse) chord() ([]Name, error) {
	var names []Name
	for {
		name, err := p.name()
		if err != nil {
			return nil, err
		}
		names = append(names, name)
		if !p.take(withWord) {
			return names, nil
		}
	}
}

func (p *verse) phrase() ([]Name, error) {
	pos := p.current().pos
	var names []Name
	for p.current().kind == nameToken {
		name, _ := p.name()
		names = append(names, name)
	}
	if len(names) < 2 {
		return nil, pos.Errorf("a phrase needs at least two names")
	}
	return names, nil
}

func (p *verse) numeral() (*big.Int, error) {
	tok := p.current()
	if !p.take(numberToken) {
		return nil, nil
	}
	value, ok := ParseNumeral(tok.text)
	if !ok {
		return nil, tok.pos.Errorf("a numeral has one sign for each decimal place, largest first; three is 𓏼, not 𓏺𓏺𓏺")
	}
	return value, nil
}

func (p *verse) opening() ([]Chord, error) {
	if !p.take(openingWord) {
		return nil, p.current().pos.Errorf("expected the opening 𓄂𓏏𓂝𓅓 as the first verse")
	}
	var chords []Chord
	var gap *big.Int
	for {
		names, err := p.chord()
		if err != nil {
			return nil, err
		}
		chords = append(chords, Chord{Names: names, Silence: gap})
		if p.current().kind == lineEnd {
			return chords, nil
		}
		gap, err = p.numeral()
		if err != nil {
			return nil, err
		}
	}
}

func (p *verse) likeness(pos Position) (Likeness, error) {
	like := Likeness{Pos: pos}
	if !p.take(silenceWord) {
		return like, p.current().pos.Errorf("expected silence after 'like'")
	}
	if p.take(heardWord) {
		return like, nil
	}
	if !p.take(ofWord) {
		return like, p.current().pos.Errorf("expected 'of' or 'that I have heard' after silence")
	}
	if p.current().kind == numberToken {
		number, err := p.numeral()
		like.Numeral = number
		return like, err
	}
	phrase, err := p.phrase()
	like.Phrase = phrase
	return like, err
}

func (p *verse) answer(pos Position) (Answer, error) {
	a := Answer{Pos: pos}
	if !p.take(ofWord) {
		return a, p.current().pos.Errorf("expected 'of' after silence in the answer")
	}
	var err error
	a.Call, err = p.chord()
	if err != nil {
		return a, err
	}
	for p.take(withoutWord) {
		name, err := p.name()
		if err != nil {
			return a, err
		}
		a.Absent = append(a.Absent, name)
	}
	a.Action, err = p.action()
	return a, err
}

func (p *verse) action() (Action, error) {
	if !p.take(writeWord) {
		names, err := p.chord()
		return Action{Kind: Speak, Names: names}, err
	}
	if p.take(silenceWord) {
		if p.take(ofWord) {
			names, err := p.phrase()
			return Action{Kind: WritePhrase, Names: names}, err
		}
		return Action{Kind: WriteSilence}, nil
	}
	if p.take(sayingWord) {
		tok := p.current()
		if p.take(signsToken) {
			return Action{Kind: WriteSigns, Signs: tok.text}, nil
		}
		return Action{}, tok.pos.Errorf("Thoth needs at least one sign to write")
	}
	return Action{}, p.current().pos.Errorf("expected a silence or 'saying' for Thoth to write")
}
