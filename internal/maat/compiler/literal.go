package compiler

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Each sign in the alphabet occupies four UTF-8 bytes.
const (
	signs = "𓂜𓏺𓏻𓏼𓏽𓏾𓏿𓐀𓐁𓐂𓄿𓃀𓎡𓂧𓇌𓆑𓎼𓉔𓇋𓆓𓎢𓃭𓅓𓈖𓍯𓊪𓈎𓂋𓋴𓏏𓅲𓆙𓅱𓐍𓏭𓊃𓎛𓈗𓈙𓏤𓊹𓊗𓂝𓍝𓐙𓆄𓏥𓊽𓐠"
	chars = "0123456789abcdefghijklmnopqrstuvwxyz \r\n:/.-;=?,%+"
)

func decodeLiteral(text string) (string, bool) {
	var out strings.Builder
	upper := false
	for _, sign := range text {
		if sign == '𓇳' && !upper {
			upper = true
			continue
		}
		i := strings.IndexRune(signs, sign)
		if i < 0 {
			return "", false
		}
		b := chars[i/len(stroke)]
		if upper {
			if b < 'a' || b > 'z' {
				return "", false
			}
			b -= 'a' - 'A'
			upper = false
		}
		out.WriteByte(b)
	}
	return out.String(), !upper
}

func scanLiteral(text string, line int) (token, bool) {
	for _, form := range [...]struct {
		prefix   string
		kind     verse
		operands int
	}{
		{"𓋴𓆓𓅓𓀀𓅓𓉐", vServe, 0},
		{"𓂞𓈖𓀀𓎛𓋴𓃀", vGift, 1},
		{"𓆓𓂧𓀀𓅓𓏛", vLiteral, 0},
		{"𓂝𓈖𓏛", vSplit, 2},
		{"𓇋𓂋𓏛𓈖", vEqual, 1},
		{"𓇋𓂋𓂜𓏛𓈖", vDifferent, 1},
		{"𓇋𓂋𓄂𓏛𓈖", vPrefix, 1},
		{"𓇋𓂋𓂜𓎛𓋴𓃀𓏛", vInvalidNumber, 2},
		{"𓏎𓈖𓀀𓏛", vCase, 0},
	} {
		tail, ok := strings.CutPrefix(text, form.prefix)
		if !ok {
			continue
		}
		t := token{kind: form.kind, line: line}
		if t.kind == vServe {
			// A service names a sibling listener. Suites only assert the port.
			var named bool
			tail, t.text, named = strings.Cut(tail, "𓅓")
			if named && !ValidName(t.text) {
				return token{}, false
			}
		}
		for i := 0; i < form.operands; i++ {
			_, n := utf8.DecodeRuneInString(tail)
			id := slices.Index(names[:], tail[:n])
			if id <= 0 {
				return token{}, false
			}
			if i == 0 {
				t.god = Register(id)
			} else {
				t.other = Register(id)
			}
			tail = tail[n:]
		}
		value, valid := decodeLiteral(tail)
		if !valid {
			return token{}, false
		}
		if t.kind == vServe || t.kind == vGift || t.kind == vInvalidNumber {
			n, err := strconv.ParseUint(value, 10, 63)
			if err != nil {
				return token{}, false
			}
			t.amount = int64(n)
		} else {
			t.text = value
		}
		return t, true
	}
	return token{}, false
}
