package compiler

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type verse uint8

const (
	eof verse = iota
	vTitle
	vSpeaker
	vHail
	vNames
	vOath
	vLeft
	vRight
	vFlip
	vEmit
	vOpen
	vClose
	vPure
	vFourfold
	vApproach
	vFrontHeavy
	vRearHeavy
	vExchangePair
	vSpeakFront
	vSpeakRear
	vAddToRear
	vAgain
	vRest
	vReport
	vGift
	vTake
	vSpeak
	vRepeat
	vEnd
	vListen
	vRecord
	vWeigh
	vExchange
	vDeny
	vOfferings
	vRange
	vCall
	vServe
	vBindStream
	vAcceptStream
	vDeadline
	vDispatchStream
	vReleaseStream
	vLine
	vBytes
	vLiteral
	vText
	vSplit
	vLower
	vTrim
	vEqual
	vDifferent
	vPrefix
	vInvalidNumber
	vStop
	vSubject
	vCase
	vExpect
)

var spelling = [...]string{
	vTitle:         "𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦",
	vSpeaker:       "𓆓𓂧𓌃𓇋𓈖𓏌𓅱𓀀",
	vHail:          "𓇋𓈖𓆓𓁷𓎡𓊹𓉻𓎟𓐙𓂝𓏏𓏭𓁦𓁦",
	vNames:         "𓇋𓅱𓀀𓂋𓐍𓎡𓅱𓇋𓂋𓈖𓎡",
	vOath:          "𓂜𓈖𓅓𓎛𓀀𓅓𓏏𓐍𓈖𓍝",
	vLeft:          "𓂜𓐍𓃀𓀀𓂧𓃀𓎛",
	vRight:         "𓂜𓐍𓃀𓀀𓋴𓍿𓄿𓏏",
	vFlip:          "𓂜𓋴𓌳𓄿𓀀",
	vEmit:          "𓂜𓋴𓂋𓅓𓁿𓀀",
	vOpen:          "𓂜𓋴𓎛𓈎𓂋𓀀",
	vClose:         "𓂜𓋴𓅓𓂋𓀀",
	vPure:          "𓇋𓅱𓀀𓃂𓎡𓅱𓇋",
	vFourfold:      "𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽",
	vApproach:      "𓊹𓊹𓇍𓂻𓂋𓍝",
	vFrontHeavy:    "𓇋𓂋𓅱𓂧𓈖𓄣𓈖𓄂𓂋𓄣𓈖𓄖",
	vRearHeavy:     "𓇋𓂋𓅱𓂧𓈖𓄣𓈖𓄖𓂋𓄣𓈖𓄂",
	vExchangePair:  "𓈙𓃀𓊵𓋴𓈖",
	vSpeakFront:    "𓆓𓂧𓀀𓎛𓋴𓃀𓊵𓈖𓄂",
	vSpeakRear:     "𓆓𓂧𓀀𓎛𓋴𓃀𓊵𓈖𓄖",
	vAddToRear:     "𓂞𓈖𓀀𓈖𓄖𓊵𓈖𓄂",
	vAgain:         "𓇋𓂋𓈙𓃀𓊵𓅱𓎛𓅓𓌃",
	vRest:          "𓊵𓊹𓏥𓅓𓋴𓏏𓋴𓈖",
	vReport:        "𓆓𓂧𓁟𓎛𓋴𓃀𓊵𓈖𓊹𓏥",
	vStop:          "𓊵𓅓𓉐",
	vReleaseStream: "𓋴𓐍𓏏𓅓𓉐",
	vExpect:        "𓍝𓈖𓏛𓁟",
}

type token struct {
	kind       verse
	god, other Register
	line       int
	amount     int64
	text       string
}

// Most small programs can be scanned with a stack-local buffer.
type tokenBuffer [128]token

// Fixed verses are recognized before those with variable spellings.
var vocabulary = buildVocabulary()

func buildVocabulary() map[string]token {
	words := make(map[string]token)
	for k, text := range spelling {
		if text != "" {
			words[text] = token{kind: verse(k)}
		}
	}
	for a := Register(1); a < SwapCounter; a++ {
		x := names[a]
		words["𓋴𓆓𓅓𓀀𓅓𓉐"+x] = token{kind: vBindStream, god: a}
		words["𓏎𓅓𓉐𓈖"+x] = token{kind: vAcceptStream, god: a}
		words["𓋹𓅓𓉐𓈖"+x] = token{kind: vDeadline, god: a}
		words["𓋴𓆓𓅓𓀀𓏛𓈖"+x] = token{kind: vLine, god: a}
		words["𓆓𓂧𓀀𓏛𓈖"+x] = token{kind: vText, god: a}
		words["𓋴𓈖𓂧𓏛𓈖"+x] = token{kind: vLower, god: a}
		words["𓋴𓂧𓏛𓈖"+x] = token{kind: vTrim, god: a}
		words["𓋴𓆓𓅓𓀀𓎛𓋴𓃀𓈖"+x] = token{kind: vListen, god: a}
		words["𓏞𓁟𓎛𓋴𓃀𓈖"+x] = token{kind: vRecord, god: a}
		words["𓈖𓎛𓅓𓈖𓀀𓊵𓅓𓂝"+x] = token{kind: vTake, god: a}
		words["𓆓𓂧𓀀𓎛𓋴𓃀𓊵𓈖"+x] = token{kind: vSpeak, god: a}
		words["𓅱𓎛𓅓𓀀𓌃𓈖"+x] = token{kind: vRepeat, god: a}
		words["𓊵𓈖"+x] = token{kind: vEnd, god: a}
		for b := Register(1); b < SwapCounter; b++ {
			y := names[b]
			words["𓂞𓅓𓉐𓈖"+x+y] = token{kind: vDispatchStream, god: a, other: b}
			words["𓋴𓆓𓅓𓀀𓏛𓅓"+x+y] = token{kind: vBytes, god: a, other: b}
			words["𓂞𓈖𓀀𓈖"+x+"𓊵𓈖"+y] = token{kind: vGift, god: a, other: b}
			words["𓇋𓂋𓅱𓂧𓈖𓄣𓈖"+x+"𓂋𓄣𓈖"+y] = token{kind: vWeigh, god: a, other: b}
			words["𓈙𓃀𓈖𓀀𓊵𓈖"+x+"𓎛𓈖𓂝𓊵𓈖"+y] = token{kind: vExchange, god: a, other: b}
			words["𓂜𓅱𓂧𓈖𓄣𓈖"+x+"𓂋𓄣𓈖"+y] = token{kind: vDeny, god: a, other: b}
			words["𓅓"+x+"𓂋"+y] = token{kind: vRange, god: a, other: b}
		}
	}
	return words
}

const stroke = "𓏺"

// A nonempty run of complete strokes starts with one stroke and is identical
// to itself shifted by one stroke. Compare UTF-8 bytes without decoding each sign.
func isStrokeRun(text string) bool {
	const width = len(stroke)
	return len(text)%width == 0 && strings.HasPrefix(text, stroke) &&
		text[width:] == text[:len(text)-width]
}

func scanGift(text string, kind verse, line int) (token, bool) {
	separator := "𓊵"
	if kind == vOfferings {
		separator = "𓏐"
	}
	for id := Register(1); id < SwapCounter; id++ {
		tail, ok := strings.CutPrefix(text, names[id])
		if !ok {
			continue
		}
		if kind == vOfferings && tail == "𓂜𓏐" {
			return token{kind: kind, line: line, god: id}, true
		}
		strokes, ok := strings.CutPrefix(tail, separator)
		if !ok || !isStrokeRun(strokes) {
			break
		}
		return token{kind: kind, line: line, god: id, amount: int64(len(strokes) / len(stroke))}, true
	}
	return token{}, false
}

func scanGifts(tokens []token, text string, line int) ([]token, bool) {
	if rest, ok := strings.CutPrefix(text, "𓂞𓈖𓀀𓈖"); ok {
		gift, valid := scanGift(rest, vGift, line)
		if !valid {
			return nil, false
		}
		return append(tokens, gift), true
	}
	if rest, ok := strings.CutPrefix(text, "𓏎𓈖𓀀𓈖"); ok {
		// Emit each offering with its original line so ordinary tokens don't
		// need storage for a list. A malformed phrase rejects the whole verse.
		for {
			part, tail, more := strings.Cut(rest, "𓈖")
			gift, valid := scanGift(part, vOfferings, line)
			if !valid {
				return nil, false
			}
			tokens = append(tokens, gift)
			if !more {
				return tokens, true
			}
			rest = tail
		}
	}
	return nil, false
}

func isSign(r rune) bool { return r >= 0x13000 && r <= 0x1342f }

func ValidName(name string) bool {
	for _, r := range name {
		if !isSign(r) {
			return false
		}
	}
	return name != ""
}

func scan(source string, scratch []token) ([]token, error) {
	tokens := scratch[:0]
	if n := strings.Count(source, "\n") + 2; n > cap(tokens) {
		tokens = make([]token, 0, n)
	}
	line := 1
	for source != "" {
		text, rest, newline := strings.Cut(source, "\n")
		source = rest
		if newline {
			text = strings.TrimSuffix(text, "\r")
		}
		if text == "" {
			return nil, fmt.Errorf("%d:1 Empty verse", line)
		}
		if t, ok := vocabulary[text]; ok {
			t.line = line
			tokens = append(tokens, t)
		} else if name, ok := strings.CutPrefix(text, "𓆓𓂧𓌃𓈖"); ok && ValidName(name) {
			tokens = append(tokens, token{kind: vCall, line: line, text: name})
		} else if name, ok := strings.CutPrefix(text, "𓍝𓈖𓌃𓈖"); ok && ValidName(name) {
			tokens = append(tokens, token{kind: vSubject, line: line, text: name})
		} else if gifts, valid := scanGifts(tokens, text, line); valid {
			tokens = gifts
		} else if t, ok := scanLiteral(text, line); ok {
			tokens = append(tokens, t)
		} else {
			for offset, r := range text {
				if !isSign(r) {
					return nil, fmt.Errorf("%d:%d Only hieroglyphs are allowed, found U+%04X", line, utf8.RuneCountInString(text[:offset])+1, r)
				}
			}
			return nil, fmt.Errorf("%d:1 Unknown verse", line)
		}
		line++
	}
	return append(tokens, token{kind: eof, line: line}), nil
}
