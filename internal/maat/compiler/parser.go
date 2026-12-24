package compiler

import (
	"math/big"
	"strings"
)

func parse(source string) (*Program, error) {
	var program Program
	var stanza *Stanza
	declaredPurity := false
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
		case declaredPurity:
			return nil, start.Errorf("nothing may follow the declaration of purity")
		case lineNumber == 1:
			if !p.take(titleWord) {
				return nil, start.Errorf("expected the title %s as the first line", titleText)
			}
			if p.current().kind != lineEnd {
				return nil, p.current().pos.Errorf("the title must stand alone on its line")
			}
		case p.take(titleWord):
			return nil, start.Errorf("the title must be the first line and cannot be repeated")
		case p.current().kind == lineEnd:
			err = checkStanza(stanza)
			stanza = nil
		case len(program.Recitation) == 0:
			program.Recitation, err = p.recitation()
		case p.take(recitationWord):
			return nil, start.Errorf("the recitation must follow the title and cannot be repeated")
		case p.take(heartWord):
			if err := checkStanza(stanza); err != nil {
				return nil, err
			}
			var heart Heart
			heart, err = p.heart(start)
			program.Stanzas = append(program.Stanzas, Stanza{Heart: heart})
			stanza = &program.Stanzas[len(program.Stanzas)-1]
		case p.take(featherWord):
			if stanza == nil {
				return nil, start.Errorf("a feather must follow its heart without a blank line")
			}
			var feather Feather
			feather, err = p.feather(start)
			stanza.Feathers = append(stanza.Feathers, feather)
		case p.take(declarationOfPurityWord):
			if p.current().kind != lineEnd {
				return nil, p.current().pos.Errorf("nothing may follow the declaration of purity")
			}
			declaredPurity = true
			err = checkStanza(stanza)
			stanza = nil
		default:
			return nil, start.Errorf("expected a heart, a feather, or the declaration of purity %s", declarationOfPurityText)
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
	end := Position{lineNumber, 1}
	if lineNumber == 1 {
		return nil, end.Errorf("expected the title %s as the first line", titleText)
	}
	if len(program.Recitation) == 0 {
		return nil, end.Errorf("expected the recitation %s followed by names after the title", recitationText)
	}
	if !declaredPurity {
		return nil, end.Errorf("the poem is missing its declaration of purity %s", declarationOfPurityText)
	}
	return &program, nil
}

func checkStanza(stanza *Stanza) error {
	if stanza != nil && len(stanza.Feathers) == 0 {
		return stanza.Heart.Pos.Errorf("a heart needs at least one feather; a blank line ends the stanza")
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

func (p *verse) recitation() ([]Chord, error) {
	if !p.take(recitationWord) {
		return nil, p.current().pos.Errorf("expected the recitation %s followed by names after the title", recitationText)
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

func (p *verse) heart(pos Position) (Heart, error) {
	heart := Heart{Pos: pos}
	if !p.take(silenceWord) {
		return heart, p.current().pos.Errorf("expected silence after 'heart'")
	}
	if p.take(heardWord) {
		return heart, nil
	}
	if !p.take(ofWord) {
		return heart, p.current().pos.Errorf("expected 'of' or 'that I have heard' after silence")
	}
	if p.current().kind == numberToken {
		number, err := p.numeral()
		heart.Numeral = number
		return heart, err
	}
	phrase, err := p.phrase()
	heart.Phrase = phrase
	return heart, err
}

func (p *verse) feather(pos Position) (Feather, error) {
	feather := Feather{Pos: pos}
	if !p.take(silenceWord) {
		return feather, p.current().pos.Errorf("expected silence after 'feather'")
	}
	if !p.take(ofWord) {
		return feather, p.current().pos.Errorf("expected 'of' after silence in the feather")
	}
	var err error
	feather.Call, err = p.chord()
	if err != nil {
		return feather, err
	}
	for p.take(denialWord) {
		name, err := p.name()
		if err != nil {
			return feather, err
		}
		feather.Denied = append(feather.Denied, name)
	}
	feather.Answer, err = p.answer()
	return feather, err
}

func (p *verse) answer() (Answer, error) {
	if !p.take(writeWord) {
		names, err := p.chord()
		return Answer{Kind: Speak, Names: names}, err
	}
	if p.take(silenceWord) {
		if p.take(ofWord) {
			names, err := p.phrase()
			return Answer{Kind: WritePhrase, Names: names}, err
		}
		return Answer{Kind: WriteSilence}, nil
	}
	if p.take(sayingWord) {
		tok := p.current()
		if p.take(signsToken) {
			return Answer{Kind: WriteSigns, Signs: tok.text}, nil
		}
		return Answer{}, tok.pos.Errorf("Thoth needs at least one sign to write")
	}
	return Answer{}, p.current().pos.Errorf("expected a silence or 'saying' for Thoth to write")
}
