package compiler

import "slices"

func Compile(source string) (*Program, error) {
	program, err := parse(source)
	if err != nil {
		return nil, err
	}
	if err := validate(program); err != nil {
		return nil, err
	}
	return program, nil
}

func validate(program *Program) error {
	spoken := make(map[string]bool)
	for _, chord := range program.Recitation {
		for _, name := range chord.Names {
			spoken[name.Text] = true
		}
	}
	for _, stanza := range program.Stanzas {
		for _, feather := range stanza.Feathers {
			if feather.Answer.Kind == Speak {
				for _, name := range feather.Answer.Names {
					spoken[name.Text] = true
				}
			}
		}
	}
	checkSpoken := func(names []Name) error {
		for _, name := range names {
			if !spoken[name.Text] {
				return name.Pos.Errorf("nobody speaks 𓍹%s𓍺", name.Text)
			}
		}
		return nil
	}
	for _, stanza := range program.Stanzas {
		if err := checkSpoken(stanza.Heart.Phrase); err != nil {
			return err
		}
		for _, feather := range stanza.Feathers {
			for _, denied := range feather.Denied {
				if slices.ContainsFunc(feather.Call, func(name Name) bool { return name.Text == denied.Text }) {
					return denied.Pos.Errorf("one feather cannot both listen for and deny 𓍹%s𓍺", denied.Text)
				}
			}
			if err := checkSpoken(feather.Call); err != nil {
				return err
			}
			if err := checkSpoken(feather.Denied); err != nil {
				return err
			}
			if feather.Answer.Kind == WritePhrase {
				if err := checkSpoken(feather.Answer.Names); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
