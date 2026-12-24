package compiler

import (
	"strings"
	"unicode/utf8"
)

func validSign(r rune) bool { return r >= 0x13000 && r <= 0x1342f }

func ValidName(name string) bool {
	return name != "" && strings.IndexFunc(name, func(r rune) bool { return !validSign(r) }) < 0
}

type tokenKind int

const (
	lineEnd tokenKind = iota
	titleWord
	recitationWord
	heartWord
	featherWord
	silenceWord
	ofWord
	heardWord
	withWord
	denialWord
	writeWord
	sayingWord
	declarationOfPurityWord
	nameToken
	numberToken
	signsToken
	unknownToken
)

const (
	titleText               = "𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦"
	recitationText          = "𓆓𓂧𓌃𓇋𓈖"
	declarationOfPurityText = "𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽"
)

var words = [...]struct {
	kind tokenKind
	text string
}{
	{titleWord, titleText},
	{recitationWord, recitationText},
	{heartWord, "𓄣"},
	{featherWord, "𓆄"},
	{silenceWord, "𓎼𓂋𓀁"},
	{ofWord, "𓈖"},
	{heardWord, "𓄔𓅓𓈖𓀀"},
	{withWord, "𓎛𓈖𓂝"},
	{denialWord, "𓂜𓆓𓂧𓀀"},
	{writeWord, "𓏞𓁟"},
	{sayingWord, "𓂋𓆓𓂧"},
	{declarationOfPurityWord, declarationOfPurityText},
}

type token struct {
	kind tokenKind
	text string
	pos  Position
}

func lexLine(line string, number int) ([]token, error) {
	pos := Position{Line: number, Column: 1}
	for _, r := range line {
		if !validSign(r) {
			return nil, pos.Errorf("unexpected character %U; use only Egyptian hieroglyphs in a verse", r)
		}
		pos.Column++
	}
	pos.Column = 1
	var tokens []token
	for line != "" {
		tok := token{pos: pos}
		width := 0
		first, size := utf8.DecodeRuneInString(line)
		switch {
		case first == '𓍹':
			i := strings.IndexAny(line[size:], "𓍹𓍺")
			if i < 0 {
				return nil, pos.Errorf("unclosed cartouche")
			}
			if strings.HasPrefix(line[size+i:], "𓍹") {
				nested := Position{number, pos.Column + 1 + utf8.RuneCountInString(line[size:size+i])}
				return nil, nested.Errorf("nested cartouche")
			}
			if i == 0 {
				return nil, pos.Errorf("empty cartouche; put at least one sign inside")
			}
			width = i + 2*size // all accepted hieroglyphs occupy four bytes
			tok.kind, tok.text = nameToken, line[size:size+i]
		case numeralSign(first):
			width = len(line)
			for i, r := range line {
				if !numeralSign(r) {
					width = i
					break
				}
			}
			tok.kind, tok.text = numberToken, line[:width]
		default:
			tok.kind, width = unknownToken, size
			for _, word := range words {
				if strings.HasPrefix(line, word.text) {
					tok.kind, width = word.kind, len(word.text)
					break
				}
			}
		}
		tokens = append(tokens, tok)
		pos.Column += utf8.RuneCountInString(line[:width])
		line = line[width:]
		if tok.kind == sayingWord && line != "" {
			tokens = append(tokens, token{signsToken, line, pos})
			pos.Column += utf8.RuneCountInString(line)
			break
		}
	}
	return append(tokens, token{kind: lineEnd, pos: pos}), nil
}
