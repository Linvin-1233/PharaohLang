package compiler

import (
	"fmt"
	"math/big"
)

type Position struct {
	Line, Column int
}

func (p Position) Errorf(format string, args ...any) error {
	return fmt.Errorf("%d:%d %s", p.Line, p.Column, fmt.Sprintf(format, args...))
}

type Name struct {
	Text string
	Pos  Position
}

// Program is the validated syntax tree. Recitation treats it as immutable.
type Program struct {
	Recitation []Chord
	Stanzas    []Stanza
}

type Chord struct {
	Names   []Name
	Silence *big.Int // nil if no numeral precedes the chord
}

type Stanza struct {
	Heart    Heart
	Feathers []Feather
}

// A heart without a numeral or phrase hears a number from the listener.
type Heart struct {
	Numeral *big.Int
	Phrase  []Name
	Pos     Position
}

type Feather struct {
	Call, Denied []Name
	Answer       Answer
	Pos          Position
}

type AnswerKind int

const (
	Speak AnswerKind = iota
	WriteSilence
	WritePhrase
	WriteSigns
)

type Answer struct {
	Kind  AnswerKind
	Names []Name // a chord to speak or a phrase to measure
	Signs string
}
