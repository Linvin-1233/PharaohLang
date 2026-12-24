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
	Opening []Chord
	Stanzas []Stanza
}

type Chord struct {
	Names   []Name
	Silence *big.Int // nil if no numeral precedes the chord
}

type Stanza struct {
	Likeness Likeness
	Answers  []Answer
}

// A likeness without a numeral or phrase hears a number from the listener.
type Likeness struct {
	Numeral *big.Int
	Phrase  []Name
	Pos     Position
}

type Answer struct {
	Call, Absent []Name
	Action       Action
	Pos          Position
}

type ActionKind int

const (
	Speak ActionKind = iota
	WriteSilence
	WritePhrase
	WriteSigns
)

type Action struct {
	Kind  ActionKind
	Names []Name // a chord to speak or a phrase to measure
	Signs string
}
