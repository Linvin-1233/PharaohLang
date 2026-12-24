package compiler

import (
	"math/big"
	"strings"
)

const (
	zeroSign    = '𓄤'
	hundredK    = '𓆐'
	millionSign = '𓁨'
)

// The first nine signs of each row encode the corresponding nonzero digits.
var places = [...]rune{'𓏺', '𓎆', '𓍢', '𓆼', '𓂭'}

// digit returns a digit's decimal place and value, or a negative place.
func digit(sign rune) (int, int) {
	for place, base := range places {
		if value := sign - base; value >= 0 && value < 9 {
			return place, int(value) + 1
		}
	}
	return -1, 0
}

func numeralSign(sign rune) bool {
	place, _ := digit(sign)
	return place >= 0 || sign == zeroSign || sign == hundredK || sign == millionSign
}

// ParseNumeral reads the unique spelling of a nonnegative integer.
func ParseNumeral(text string) (*big.Int, bool) {
	if text == string(zeroSign) {
		return new(big.Int), true
	}
	if text == "" {
		return nil, false
	}
	var decimal strings.Builder
	empty := [6]byte{'0', '0', '0', '0', '0', '0'}
	group := empty
	nextPlace := 5
	for _, sign := range text {
		switch sign {
		case millionSign:
			if decimal.Len() == 0 {
				if group == [6]byte{'0', '0', '0', '0', '0', '1'} {
					return nil, false // the leading one must be omitted
				}
				if group == empty {
					group[5] = '1'
				}
			}
			decimal.Write(group[:])
			group = empty
			nextPlace = 5
		case hundredK:
			if nextPlace != 5 || group[0] == '9' {
				return nil, false
			}
			group[0]++
		default:
			place, value := digit(sign)
			if place < 0 || place >= nextPlace {
				return nil, false
			}
			group[5-place] = '0' + byte(value)
			nextPlace = place
		}
	}
	decimal.Write(group[:])
	return new(big.Int).SetString(decimal.String(), 10)
}

// FormatNumeral spells a nonnegative integer in hieroglyphs.
func FormatNumeral(number *big.Int) string {
	if number.Sign() == 0 {
		return string(zeroSign)
	}
	digits := number.String()
	first := len(digits) % 6
	if first == 0 {
		first = 6
	}
	var text strings.Builder
	if first != 1 || digits[0] != '1' || len(digits) == 1 {
		writeGroup(&text, digits[:first])
	}
	for i := first; i < len(digits); i += 6 {
		text.WriteRune(millionSign)
		writeGroup(&text, digits[i:i+6])
	}
	return text.String()
}

func writeGroup(text *strings.Builder, digits string) {
	for i := range digits {
		value := digits[i] - '0'
		if value == 0 {
			continue
		}
		place := len(digits) - i - 1
		if place == 5 {
			for j := byte(0); j < value; j++ {
				text.WriteRune(hundredK)
			}
		} else {
			text.WriteRune(places[place] + rune(value) - 1)
		}
	}
}
