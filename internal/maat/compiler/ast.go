package compiler

// Register identifies a deity. Zero denotes a literal operand.
type Register uint8

var names = [...]string{"", "𓁚", "𓁟", "𓁠", "𓁢", "𓁣", "𓁥", "𓁦", "𓁩"}

func (r Register) String() string {
	if r >= SwapCounter {
		return ""
	}
	return names[r]
}

// SwapCounter is the scratch register reserved for processions.
const SwapCounter Register = Register(len(names))

type Operation uint8

const (
	Left Operation = iota
	Right
	Flip
	Emit
	Loop
	Add
	Decrement
	PrintUnary
	ReadInteger
	WriteInteger
	Swap
	AssertAtMost
	IfGreater
	WhilePositive
	Call
	ServeTCP
	BindStream
	AcceptStream
	SetDeadline
	DispatchStream
	ReleaseStream
	ReadLine
	ReadBytes
	WriteLiteral
	WriteText
	SplitText
	LowerText
	TrimText
	IfEqual
	IfDifferent
	IfPrefix
	IfInvalidNumber
	Stop
	TestSubject
	CaseInput
	ExpectOutput
)

// Program is the syntax tree for a source file or a nested block.
type Program []Statement

// Statement keeps a file reference in Text. The loader fills Body after
// compiling the referenced file. Ordinary blocks already have a Body.
type Statement struct {
	Op            Operation
	Target, Other Register
	Amount        int64
	Line          int
	Body          Program
	Text          string
}
