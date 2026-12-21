// Package compiler translates one source string into a Ma'at syntax tree.
// File resolution and execution belong to the caller.
package compiler

// Compile validates one source without reading any files.
func Compile(source string) (Program, error) {
	var scratch tokenBuffer
	tokens, err := scan(source, scratch[:])
	if err != nil {
		return nil, err
	}
	return parse(tokens)
}
