package maat

// Compile validates the entire source, including unreachable branches.
func Compile(source string) (Program, error) {
	var scratch tokenBuffer
	tokens, err := scan(source, scratch[:])
	if err != nil {
		return nil, err
	}
	return parse(tokens)
}
