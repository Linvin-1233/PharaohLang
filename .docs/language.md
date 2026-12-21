# Ma'at language specification

[Getting started](getting-started.md) · [Examples](examples.md)

## Source and scope

The verse form follows UCL's [Book of the Dead, spell 125A, Papyrus of Nu](https://www.ucl.ac.uk/museums-static/digitalegypt/literature/religious/bd125a.html) (British Museum EA 10477). Ma'at selects the arrival title, recitation formula, greeting, denials and declaration of purity. The fourfold recitation can be written out or marked on one line.

The linear hieroglyphic spellings below follow the transliteration. Ma'at fixes the spelling, line breaks, selection of verses and computational meanings. Validation covers this specific adaptation. It cannot assess arbitrary Egyptian prose or accept spelling variants from other manuscripts.

## Source files

- Use Egyptian hieroglyphs in U+13000 through U+1342F for the file stem and `.maat` for the extension. Parent directories are unrestricted.
- Use UTF-8 without a BOM and LF or CRLF line breaks. A single final newline is optional. Blank lines, indentation, spaces, comments, formatting controls and other characters are forbidden.
- Each line must exactly match a whole verse below. Transliterations and glosses are for readers only.

## Structure

| Position | Hieroglyphs | Transliteration | Sense |
| --- | --- | --- | --- |
| First line | 𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦 | ḏdt ḫft sprt r wsḫt nt mꜣꜥty | Words on reaching the Hall of the Two Truths |
| Second line | 𓆓𓂧𓌃𓇋𓈖𓏌𓅱𓀀 | ḏd-mdw in Nw | Nu recites |
| Third line | 𓇋𓈖𓆓𓁷𓎡𓊹𓉻𓎟𓐙𓂝𓏏𓏭𓁦𓁦 | i.nḏ ḥr.k nṯr ꜥꜣ nb mꜣꜥty | Greetings, great god and lord of the Two Truths |
| Body | See below | | Choose either tape denials or the register form. Mixing forms is invalid. |
| Last four lines | 𓇋𓅱𓀀𓃂𓎡𓅱𓇋 | iw.i wꜥb.kwi | I am pure |
| Or a single last line | 𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽 | iw.i wꜥb.kwi sp fd | I am pure, four times |

## Body

The tape form requires at least one denial or file call. The tape extends indefinitely in both directions. All bits start clear and the head starts at the origin.

| Hieroglyphs | Transliteration | Sense | Operation |
| --- | --- | --- | --- |
| 𓂜𓐍𓃀𓀀𓂧𓃀𓎛 | n ḫb.i dbḥ | I have not diminished the measure | Move left one cell |
| 𓂜𓐍𓃀𓀀𓋴𓍿𓄿𓏏 | n ḫb.i sṯꜣt | I have not shortened the cord | Move right one cell |
| 𓂜𓋴𓌳𓄿𓀀 | n smꜣ.i | I have not slain | Flip the current bit |
| 𓂜𓋴𓂋𓅓𓁿𓀀 | n srm.i | I have not made anyone weep | Emit 𓂜 for zero or 𓏺 for one |
| 𓂜𓋴𓎛𓈎𓂋𓀀 | n sḥqr.i | I have not made anyone hungry | Skip the matching loop if the current bit is zero |
| 𓂜𓋴𓅓𓂋𓀀 | n smr.i | I have not caused suffering | Return to the matching opening verse to test again |

Loops nest and pair from the inside out. The test always uses the cell under the head. An empty loop skips on zero and runs forever on one. A purity verse cannot close a loop.

The [loop example](../examples/𓉐/loops/𓍯.maat) sets the origin and its right neighbor, then returns to the origin. Each iteration emits one bit and moves right. The loop exits two cells to the right of the origin. The final denial emits zero, completing the output `𓏺𓏺𓂜`.

## Calling another file

Write `𓆓𓂧𓌃𓈖` followed by a hieroglyphic file stem in either body form. The verse `𓆓𓂧𓌃𓈖𓏻` calls `𓏻.maat` in the same directory as the caller. The file must contain a complete spell with its own opening and ending. A call can appear inside a loop, condition, listener, handler or test case. Services and test suites are entry points and cannot be called as helpers.

Each call runs the named body and resumes at the next verse. Reaching the end of the file or executing `𓊵𓅓𓉐` returns to the caller. Calls share integer and text registers, tape and head position, input, output and any resource limits. Each separate connection or test execution still gets fresh state.

The [three-file example](../examples/𓉐/modules/README.md) reads 6 into 𓁚 and calls `𓏽.maat`. These two verses in that file double the register twice, leaving 24 for the caller to print.

```text
𓆓𓂧𓌃𓈖𓏻
𓆓𓂧𓌃𓈖𓏻
```

The loader compiles each referenced file once per invocation. Every call executes its body, even if another call already used it. Missing files, syntax errors and reference cycles fail before execution, including calls inside skipped branches. File stems cannot contain paths or extensions. Use `--check` on the entry file to validate the entire dependency tree.

## Named registers

Line four opens the register form with `𓇋𓅱𓀀𓂋𓐍𓎡𓅱𓇋𓂋𓈖𓎡` (I know your name). Follow it with at least one verse from the table, then `𓂜𓈖𓅓𓎛𓀀𓅓𓏏𓐍𓈖𓍝` (I have not tampered with the plumb line of the scales) and either purity ending from the [structure table](#structure). The framing draws on spell 125A. Ma'at supplies the following stylized formulas and their computational meanings.

Each name denotes an independent nonnegative arbitrary-precision integer initialized to zero. Replace any deity in the examples with one of these signs, selected from [Gardiner group C](https://www.phrp.be/ListSignsInGroup.php?GroupKey=3).

| 𓁚 | 𓁟 | 𓁠 | 𓁢 | 𓁣 | 𓁥 | 𓁦 | 𓁩 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Ra | Thoth | Khnum | Anubis | Seth | Hathor | Ma'at | Amun |

| Complete example | Sense | Operation |
| --- | --- | --- |
| 𓂞𓈖𓀀𓈖𓁚𓊵𓏺𓏺 | I give Ra two offerings | Add the number of trailing 𓏺 strokes. At least one is required. |
| 𓂞𓈖𓀀𓈖𓁚𓊵𓈖𓁟 | I give Ra as much as Thoth holds | Add the second value to the first. Repeating the same name doubles its value. |
| 𓈖𓎛𓅓𓈖𓀀𓊵𓅓𓂝𓁚 | I reclaim one offering from Ra | Subtract one, leaving zero unchanged. |
| 𓇋𓂋𓅱𓂧𓈖𓄣𓈖𓁚𓂋𓄣𓈖𓁟 | If Ra's heart outweighs Thoth's | Execute the block once if the first value strictly exceeds the second. |
| 𓈙𓃀𓈖𓀀𓊵𓈖𓁚𓎛𓈖𓂝𓊵𓈖𓁟 | I exchange the offerings of Ra and Thoth | Swap both values. |
| 𓅱𓎛𓅓𓀀𓌃𓈖𓁚 | I recite again for Ra | Repeat while the value is positive, testing before each iteration. No automatic decrement occurs. |
| 𓊵𓈖𓁚 | Peace to Ra | Close the innermost comparison or repetition. Name its first deity. |
| 𓆓𓂧𓀀𓎛𓋴𓃀𓊵𓈖𓁚 | I proclaim the number of Ra's offerings | Emit one 𓏺 per offering followed by 𓂜. Zero emits only 𓂜. |
| 𓋴𓆓𓅓𓀀𓎛𓋴𓃀𓈖𓁚 | I hear Ra's tally | Replace Ra's value with the next nonnegative decimal integer from stdin. |
| 𓏞𓁟𓎛𓋴𓃀𓈖𓁚 | Thoth records Ra's tally | Write the value in decimal to stdout followed by a newline. |

[Temple offerings](../examples/𓉐/temple-offerings/𓊵.maat) uses the last two verses to exchange data. Decimal digits appear only in external input and output. Source remains hieroglyphic. Input fields are separated by ASCII whitespace. Missing, negative or malformed integers fail when read.

[Register bubble sort](../examples/𓉐/bubble-sort/𓍝.maat) stores six values and compares five adjacent pairs each pass. Edit the offerings on lines 5–9 to change values, omitting a gift for zero. Values may exceed five. Changing the number of elements requires adjusting the comparisons, pass count and output verses.

## Stanzas

[The verse example](../examples/𓉐/bubble-sort/𓍝𓆄.maat) uses Ma'at's own stylized formulas within the named register form. Choose one of the two endings above. Mixing them is invalid.

**Parallel offerings** follow “I know your name” immediately. Start each line with `𓏎𓈖𓀀𓈖` and give one or more shares separated by `𓈖`. After each name write `𓏐` and at least one 𓏺 stroke, or `𓂜𓏐` for no bread. The lines establish a single ordered list of up to eight distinct deities. Ordinary gifts may add more later.

```
𓏎𓈖𓀀𓈖𓁚𓏐𓏺𓏺𓏺𓏺𓏺𓈖𓁟𓏐𓏺
𓏎𓈖𓀀𓈖𓁠𓏐𓏺𓏺𓏺𓏺𓈖𓁢𓏐𓏺𓏺
𓏎𓈖𓀀𓈖𓁣𓂜𓏐𓈖𓁥𓏐𓏺𓏺
```

**Approaching the scales** takes the following lines in order. Both endpoints must be listed. Traversal can run backwards. Equal endpoints produce no pairs. Each pair reads the results of the previous pair.

| Position | Example | Meaning |
| --- | --- | --- |
| Range | 𓅓𓁚𓂋𓁥 | From Ra to Hathor, inclusive |
| Approach | 𓊹𓊹𓇍𓂻𓂋𓍝 | Visit the first and second, then the second and third, and so on |
| Optional condition | 𓇋𓂋𓅱𓂧𓈖𓄣𓈖𓄂𓂋𓄣𓈖𓄖 or 𓇋𓂋𓅱𓂧𓈖𓄣𓈖𓄖𓂋𓄣𓈖𓄂 | Act only if the first or the second is strictly heavier |
| One action | 𓈙𓃀𓊵𓋴𓈖 or 𓂞𓈖𓀀𓈖𓄖𓊵𓈖𓄂 | Swap the pair or add the first value to the second |
| Alternative actions | 𓆓𓂧𓀀𓎛𓋴𓃀𓊵𓈖𓄂 or 𓆓𓂧𓀀𓎛𓋴𓃀𓊵𓈖𓄖 | Proclaim just the first or second value |
| Optional refrain | 𓇋𓂋𓈙𓃀𓊵𓅱𓎛𓅓𓌃 | Only after a conditional exchange. If any swap occurred, repeat the whole pass without repeating the offerings |
| Close | 𓊵𓊹𓏥𓅓𓋴𓏏𓋴𓈖 | Let the gods rest in their places |

`𓆓𓂧𓁟𓎛𓋴𓃀𓊵𓈖𓊹𓏥` asks Thoth to proclaim all values in offering order. Replace lines 10–12 of the example with `𓂞𓈖𓀀𓈖𓄖𓊵𓈖𓄂` to compute prefix sums of 5, 6, 10, 12, 12, 14. The parser expands stanzas into register instructions, reserving a private swap counter for repetition.

**Oaths** are register statements. For example, `𓂜𓅱𓂧𓈖𓄣𓈖𓁚𓂋𓄣𓈖𓁟` swears that Ra's heart does not outweigh Thoth's. Execution stops at that line if Ra's value is greater. The final denial about the scales is still required.

## Text and TCP streams

Each deity has an initially empty byte string as well as an integer. The two are independent. Integer operations, including exchanges, leave the strings alone. The following register verses work on standard streams or on a TCP connection.

| Verse | Operation |
| --- | --- |
| 𓋴𓆓𓅓𓀀𓏛𓈖𓁚 | Read through the next LF into Ra's string, keeping the terminator |
| 𓋴𓆓𓅓𓀀𓏛𓅓𓁚𓁟 | Read exactly Thoth's integer count of bytes into Ra's string |
| 𓆓𓂧𓀀𓏛𓈖𓁚 | Write Ra's bytes unchanged |
| 𓆓𓂧𓀀𓅓𓏛𓇳𓍯𓇳𓎢𓈗𓈙 | Write the literal `OK` followed by CR and LF |
| 𓂞𓈖𓀀𓎛𓋴𓃀𓁚𓏽𓂜𓐂𓏿 | Add the decimal literal 4096 to Ra |
| 𓂝𓈖𓏛𓁚𓁟𓊹 | Split Ra's string at the first slash. Put the prefix in Thoth and leave the suffix in Ra. Without a match, Thoth gets everything and Ra becomes empty. The names must differ. |
| 𓂝𓈖𓏛𓁚𓁟 | With no separator, trim whitespace and move the first whitespace-delimited word to Thoth. Leave the trimmed remainder in Ra. |
| 𓋴𓈖𓂧𓏛𓈖𓁚 | Lowercase Ra's string |
| 𓋴𓂧𓏛𓈖𓁚 | Trim whitespace at both ends of Ra's string |
| 𓇋𓂋𓏛𓈖𓁚𓊹 | If Ra's string equals `/`, enter the block |
| 𓇋𓂋𓂜𓏛𓈖𓁚𓊹 | If Ra's string differs from `/`, enter the block |
| 𓇋𓂋𓄂𓏛𓈖𓁚𓊹 | If Ra's string starts with `/`, remove that prefix and enter the block |
| 𓇋𓂋𓂜𓎛𓋴𓃀𓏛𓁚𓁟𓏻𓏾𓏿 | Convert Ra's string of 1 to 256 ASCII digits to Thoth's integer. On failure, leave Thoth unchanged and enter the block. The final digits set the maximum width. |
| 𓊵𓅓𓉐 | Leave this file and its enclosing blocks. Return to the caller or finish the top-level execution. |

Close a conditional with the blessing for its first deity. The examples above close with `𓊵𓈖𓁚`. A text read may consume at most 65,536 bytes including the terminator. An incomplete read fails. Whitespace and lowercase operations use Unicode. Splitting on a literal, prefix tests and equality operate on exact bytes.

### Literal alphabet

Ma'at uses the following signs for literal bytes. Prefix a letter with `𓇳` to uppercase it. Numeric operands use only digit signs and fit in a nonnegative signed 64-bit integer. Register arithmetic remains arbitrary precision.

| 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 𓂜 | 𓏺 | 𓏻 | 𓏼 | 𓏽 | 𓏾 | 𓏿 | 𓐀 | 𓐁 | 𓐂 |

| a | b | c | d | e | f | g | h | i | j | k | l | m |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 𓄿 | 𓃀 | 𓎡 | 𓂧 | 𓇌 | 𓆑 | 𓎼 | 𓉔 | 𓇋 | 𓆓 | 𓎢 | 𓃭 | 𓅓 |

| n | o | p | q | r | s | t | u | v | w | x | y | z |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 𓈖 | 𓍯 | 𓊪 | 𓈎 | 𓂋 | 𓋴 | 𓏏 | 𓅲 | 𓆙 | 𓅱 | 𓐍 | 𓏭 | 𓊃 |

| Space | CR | LF | `:` | `/` | `.` | `-` | `;` | `=` | `?` | `,` | `%` | `+` |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 𓎛 | 𓈗 | 𓈙 | 𓏤 | 𓊹 | 𓊗 | 𓂝 | 𓍝 | 𓐙 | 𓆄 | 𓏥 | 𓊽 | 𓐠 |

### TCP listener

Immediately after “I know your name”, write `𓋴𓆓𓅓𓀀𓅓𓉐`, the decimal port (1–65535), `𓅓` and the hieroglyphic name of a sibling listener without its extension. For example, `𓋴𓆓𓅓𓀀𓅓𓉐𓐁𓂜𓐁𓂜𓅓𓉐` selects `𓉐.maat` and port 8080. The remaining register body runs once per dispatched connection with fresh registers and the socket as both input and output. Returning closes the connection. Without the listener verse the same body runs once on stdin and stdout.

The [HTTP example's listener](../examples/𓉐/http/𓉐.maat) runs a Ma'at loop that admits up to 64 simultaneous handlers and closes excess connections. It sets a 10-second I/O deadline, 1 MiB in each direction and 100,000 executed instructions per handler. An error ends that connection. The runtime sends no protocol-specific error message.

The CLI loads the named listener relative to the service file on each invocation. The listener cannot itself be a service or test suite. Checking the service with `--check` validates the listener and all called files without opening a socket. Only the listener and helpers it calls have a socket context for the following operations. The runtime owns the operating system sockets and starts each handler in a separate goroutine.

| Library verse | Operation |
| --- | --- |
| 𓋴𓆓𓅓𓀀𓅓𓉐𓁦 | Open the declared loopback port or use the suite's listener. Store its address in the text register of 𓁦. |
| 𓏎𓅓𓉐𓈖𓁥 | Flush output, accept one connection and record the active handler count in 𓁥. |
| 𓋹𓅓𓉐𓈖𓁠 | Set the pending connection's deadline in seconds from now using 𓁠. A failure closes that connection. |
| 𓂞𓅓𓉐𓈖𓁢𓁣 | Transfer the pending connection to a fresh handler using 𓁢 for the byte limit and 𓁣 for the instruction limit. |
| 𓋴𓐍𓏏𓅓𓉐 | Close any connection still pending after the admission decision. |

The [HTTP example](examples.md#weighing-the-heart-over-http) implements a request parser and writes its own status lines, headers and bodies using these operations.

## Testing another spell

A suite is a register program. Immediately after “I know your name”, write `𓍝𓈖𓌃𓈖` followed by the name of a sibling program without its extension. For example, `𓍝𓈖𓌃𓈖𓄣𓆄` selects `𓄣𓆄.maat` in the same folder. A suite cannot target a suite.

By default, the subject runs once per case on in-memory streams. For a TCP service this runs the handler without loading the listener file or opening a socket. To exercise TCP, write the listener prefix and port alone after the subject name, for example `𓋴𓆓𓅓𓀀𓅓𓉐𓐁𓂜𓐁𓂜`. The declared port must match. The suite uses the listener named by the service with an ephemeral IPv4 loopback port and one connection per case.

Write at least one case, then the usual denial about the scales and purity ending.

| Verse | Meaning |
| --- | --- |
| 𓏎𓈖𓀀𓏛𓇌𓎡𓉔𓍯 | Start the case named `echo`. The suffix uses the literal alphabet. |
| 𓆓𓂧𓀀𓅓𓏛𓄿𓈙 | Produce the two input bytes `a\n`. |
| 𓍝𓈖𓏛𓁟 | Begin the expected output. |
| 𓆓𓂧𓀀𓅓𓏛𓄿𓈙 | Expect the exact bytes `a\n` back. |

Both halves are nonempty sequences of register verses. Each starts with fresh registers and empty input. Their output can include literal bytes, computed numbers and repeated sequences. To produce zero bytes, use the stop verse alone. The stream limits on instructions and bytes apply to each execution.

Run a suite like any other spell. Cases can run concurrently. Reports follow source order. A byte mismatch reports the case name, source lines and first differing byte, counting from one. Any failure sets the exit status to 1. With `--check`, the loader resolves the subject and checks its dependencies without running any cases.

## Compiler and runtime

The [compiler](../internal/maat/compiler/compiler.go) accepts a source string and returns an abstract syntax tree. Its lexer and parser recognize calls, listener declarations and test subjects. Each reference records a name and a source line. The compiler has no dependency on the loader, interpreter or example programs.

The [loader](../internal/maat/loader.go) reads the entry file, calls the compiler for each required source and links the resulting trees. This is where missing files, cycles and incompatible references are diagnosed. The CLI stops here for `--check`.

The [interpreter](../internal/maat/interpreter.go) executes the linked program. It supplies streams and socket operations to Ma'at code. The HTTP routes, response headers and connection admission policy live in [the example files](../examples/𓉐/http/README.md).

Run `go test ./internal/maat/compiler` to test the compiler alone or `go test ./cmd/... ./internal/...` to include loading, execution and the CLI. Both commands work without the examples directory. The [example tests](../examples/examples_test.go) exercise the toolchain separately with `go test ./examples`.

## Computational power

The moves, flip and paired loop verses directly implement the [computational core of Boolfuck](https://samuelhughes.com/boof/). A finite input can be encoded in a prefix of moves and flips that returns the head to the origin. The opening and closing formulas leave machine state unchanged. This gives Turing completeness with unbounded storage. The Go interpreter uses `int64` for common positions and `math/big.Int` outside that range. It stores only set bits. Actual runs are subject to host resource limits.

## Validation and execution

The lexer recognizes whole verses. The parser checks the structure and builds an AST with nested loops. The interpreter receives only validated programs. Static checks do not determine termination.

Lines and columns start at one. A hieroglyph counts as one column. An illegal character reports its Unicode code point. Unknown or misplaced verses point to the start of the line. An unclosed loop points to the unmatched opening verse. A failed compile prevents all execution. A broken oath at runtime leaves earlier output intact.
