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
	for _, chord := range program.Opening {
		for _, name := range chord.Names {
			spoken[name.Text] = true
		}
	}
	for _, stanza := range program.Stanzas {
		for _, answer := range stanza.Answers {
			if answer.Action.Kind == Speak {
				for _, name := range answer.Action.Names {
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
		if err := checkSpoken(stanza.Likeness.Phrase); err != nil {
			return err
		}
		for _, answer := range stanza.Answers {
			for _, absent := range answer.Absent {
				if slices.ContainsFunc(answer.Call, func(name Name) bool { return name.Text == absent.Text }) {
					return absent.Pos.Errorf("𓍹%s𓍺 cannot be both heard and absent in one answer", absent.Text)
				}
			}
			if err := checkSpoken(answer.Call); err != nil {
				return err
			}
			if err := checkSpoken(answer.Absent); err != nil {
				return err
			}
			if answer.Action.Kind == WritePhrase {
				if err := checkSpoken(answer.Action.Names); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
