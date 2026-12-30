package maat

import (
	"math/big"

	"maat/internal/maat/compiler"
)

var nextBreath = big.NewInt(1)

type phrase struct {
	names []compiler.Name
	heard []sighting
}

type sighting struct {
	at, silence *big.Int
}

func newPhrase(names []compiler.Name) *phrase {
	if len(names) == 0 {
		return nil
	}
	return &phrase{names: names, heard: make([]sighting, len(names))}
}

// Keep only the latest hearing of each prefix. Updating backwards keeps names
// from this breath from completing two consecutive positions in the phrase.
func (p *phrase) hear(now *big.Int, names map[string]bool) {
	for i := len(p.names) - 1; i >= 1; i-- {
		if previous := p.heard[i-1]; names[p.names[i].Text] && previous.at != nil {
			gap := new(big.Int).Sub(now, previous.at)
			gap.Sub(gap, nextBreath)
			gap.Add(gap, previous.silence)
			p.heard[i] = sighting{at: now, silence: gap}
		}
	}
	if names[p.names[0].Text] {
		p.heard[0] = sighting{at: now, silence: new(big.Int)}
	}
}

func (p *phrase) silence() *big.Int {
	return p.heard[len(p.heard)-1].silence
}
