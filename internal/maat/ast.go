package maat

// Zero denotes a literal operand. The last slot is private to processions.
type register uint8

var names = [...]string{"", "𓁚", "𓁟", "𓁠", "𓁢", "𓁣", "𓁥", "𓁦", "𓁩"}

const swaps register = register(len(names))

type operation uint8

const (
	left operation = iota
	right
	flip
	emit
	loop
	add
	decrement
	printUnary
	readInteger
	writeInteger
	swap
	assertAtMost
	ifGreater
	whilePositive
)

type Program []statement

type statement struct {
	op            operation
	target, other register
	amount        int64 // literal stroke count, bounded by the source length
	line          int
	body          Program
}
