# Ma'at examples

[Build the CLI](getting-started.md#build-and-run) and run these commands from the repository root. On Windows, use `./dist/maat.exe`. To experiment, copy a program outside `examples/` so your edits leave the test inputs unchanged.

## Bit tape and loops

Start with the [first spell](getting-started.md#first-spell). Each [denial](language.md#body) moves the head, flips a bit, emits a bit or controls a loop.

| Program | What the program does | Output |
| --- | --- | --- |
| [First spell](../examples/𓂀.maat) | Flip and emit the bit at the origin | `𓏺` |
| [Moving in a loop](../examples/𓍯.maat) | Scan two set bits and stop on a clear bit | `𓏺𓏺𓂜` |
| [Nested loops](../examples/𓃀𓏏.maat) | Start left of the origin, read consecutive bits and clear them | `𓏺𓏺𓂜𓂜` |

## Fibonacci numbers

The Fibonacci and sorting programs use unary output. Count each `𓏺` as one and end each number at `𓂜`. A lone `𓂜` represents zero. Both Fibonacci programs emit 0, 1, 1, 2, 3, 5, 8, 13, 21, 34.

```sh
./dist/maat examples/𓆣𓁟.maat
./dist/maat examples/𓆣.maat
```

The [register version](../examples/𓆣𓁟.maat) takes 17 lines. Change the number of `𓏺` signs at the end of line 6 to adjust the term count.

The [tape version](../examples/𓆣.maat) starts with 0 and 1. Each round emits the first value, then replaces the pair with the second value and their sum. Lines 4–23 contain ten pairs of flip and move-right verses. Add one pair for each extra term.

## Bubble sort

All three programs sort 5, 1, 4, 2, 0, 2 into 0, 1, 2, 2, 4, 5.

```sh
./dist/maat examples/𓍝𓆄.maat
./dist/maat examples/𓍝.maat
./dist/maat examples/𓈗.maat
```

### A spell to bring the gods to their places

The [16-line version](../examples/𓍝𓆄.maat) uses a [stanza](language.md#stanzas) to visit adjacent pairs. The central lines have this meaning in Ma'at.

> From Ra to Hathor, two by two,<br>
> let the gods approach the scales.<br>
> If the first heart outweighs the second,<br>
> let the two exchange their bread.<br>
> If one loaf changes hands, recite again.

Remove the refrain on line 12 to stop after one pass. The result is 1, 4, 2, 0, 2, 5.

### Named registers

The [39-line version](../examples/𓍝.maat) spells out each comparison. Lines 5–9 give offerings to five deities. The fifth register 𓁣 receives none and starts at zero. The five offerings to 𓁦 on line 10 control the pass count.

### Bit tape

The [tape version](../examples/𓈗.maat) stores six values. Each value occupies five data bits, with that many consecutive ones starting at the left. Each pass compares adjacent values from left to right. When only the left bit is set, the program moves it to the right. This leaves the smaller value on the left and the larger on the right. Each pass compares one fewer pair.

To change the input, replace lines 4–125 with six blocks from the table in any order. Repetitions are allowed. Keep the first three lines and everything from the original line 126 onward.

| Value | 0 | 1 | 2 | 3 | 4 | 5 |
| --- | --- | --- | --- | --- | --- | --- |
| Original lines | 88–105 | 27–45 | 68–87 | 46–67 except line 62 | 46–67 | 4–26 |

## Temple offerings

The goal is to maximize the total collected without taking offerings from adjacent altars.

[examples/𓊵.maat](../examples/𓊵.maat) reads the number of altars and then one nonnegative offering count per altar. This example prints `11` by taking 5, 4 and 2 from the first, third and sixth altars.

```sh
printf '6\n5 1 4 2 0 2\n' | ./dist/maat examples/𓊵.maat
```

In PowerShell, use the same input on one line.

```powershell
'6 5 1 4 2 0 2' | ./dist/maat.exe examples/𓊵.maat
```

Ra 𓁚 holds the best total skipping the current altar and Thoth 𓁟 the best total taking it. Anubis 𓁢 adds the new offering to Ra's previous value, since taking this altar requires skipping the preceding one. Ra keeps the larger of the two previous totals and Thoth receives Anubis's new total. The larger final total wins. Ma'at 𓁦 counts the remaining altars. The program makes one pass using four registers.
