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

The tape form requires at least one denial. The tape extends indefinitely in both directions. All bits start clear and the head starts at the origin.

| Hieroglyphs | Transliteration | Sense | Operation |
| --- | --- | --- | --- |
| 𓂜𓐍𓃀𓀀𓂧𓃀𓎛 | n ḫb.i dbḥ | I have not diminished the measure | Move left one cell |
| 𓂜𓐍𓃀𓀀𓋴𓍿𓄿𓏏 | n ḫb.i sṯꜣt | I have not shortened the cord | Move right one cell |
| 𓂜𓋴𓌳𓄿𓀀 | n smꜣ.i | I have not slain | Flip the current bit |
| 𓂜𓋴𓂋𓅓𓁿𓀀 | n srm.i | I have not made anyone weep | Emit 𓂜 for zero or 𓏺 for one |
| 𓂜𓋴𓎛𓈎𓂋𓀀 | n sḥqr.i | I have not made anyone hungry | Skip the matching loop if the current bit is zero |
| 𓂜𓋴𓅓𓂋𓀀 | n smr.i | I have not caused suffering | Return to the matching opening verse to test again |

Loops nest and pair from the inside out. The test always uses the cell under the head. An empty loop skips on zero and runs forever on one. A purity verse cannot close a loop.

The [loop example](../examples/𓍯.maat) sets the origin and its right neighbor, then returns to the origin. Each iteration emits one bit and moves right. The loop exits two cells to the right of the origin. The final denial emits zero, completing the output `𓏺𓏺𓂜`.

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

[Temple offerings](../examples/𓊵.maat) uses the last two verses to exchange data. Decimal digits appear only in external input and output. Source remains hieroglyphic. Input fields are separated by ASCII whitespace. Missing, negative or malformed integers fail when read.

[Register bubble sort](../examples/𓍝.maat) stores six values and compares five adjacent pairs each pass. Edit the offerings on lines 5–9 to change values, omitting a gift for zero. Values may exceed five. Changing the number of elements requires adjusting the comparisons, pass count and output verses.

## Stanzas

[The verse example](../examples/𓍝𓆄.maat) uses Ma'at's own stylized formulas within the named register form. Choose one of the two endings above. Mixing them is invalid.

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

## Computational power

The moves, flip and paired loop verses directly implement the [computational core of Boolfuck](https://samuelhughes.com/boof/). A finite input can be encoded in a prefix of moves and flips that returns the head to the origin. The opening and closing formulas leave machine state unchanged. This gives Turing completeness with unbounded storage. The Go interpreter uses `int64` for common positions and `math/big.Int` outside that range. It stores only set bits. Actual runs are subject to host resource limits.

## Validation and execution

The lexer recognizes whole verses. The parser checks the structure and builds an AST with nested loops. The interpreter receives only validated programs. Static checks do not determine termination.

Lines and columns start at one. A hieroglyph counts as one column. An illegal character reports its Unicode code point. Unknown or misplaced verses point to the start of the line. An unclosed loop points to the unmatched opening verse. A failed compile prevents all execution. A broken oath at runtime leaves earlier output intact.
