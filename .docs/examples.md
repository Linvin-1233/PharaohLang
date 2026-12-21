# Ma'at examples

[Build the CLI](getting-started.md#build-and-run) and run these commands from the repository root. On Windows, use `./dist/maat.exe`. To experiment, copy the program's folder outside `examples/` so your edits leave the test inputs unchanged.

Each guide below includes commands you can run from its own folder.

| Guide under [examples/𓉐/](../examples/𓉐/) | Programs |
| --- | --- |
| [basics](../examples/𓉐/basics/README.md) | Flip and emit one bit |
| [loops](../examples/𓉐/loops/README.md) | Moving loop and nested loops |
| [fibonacci](../examples/𓉐/fibonacci/README.md) | Bit tape and register versions |
| [bubble-sort](../examples/𓉐/bubble-sort/README.md) | Bit tape, register and stanza versions |
| [temple-offerings](../examples/𓉐/temple-offerings/README.md) | Maximize offerings from nonadjacent altars |
| [modules](../examples/𓉐/modules/README.md) | Quadruple an integer using nested calls to sibling files |
| [http](../examples/𓉐/http/README.md) | Serve GET, HEAD and POST requests and test them over TCP or in memory |

## Bit tape and loops

Start with the [first spell](getting-started.md#first-spell). Each [denial](language.md#body) moves the head, flips a bit, emits a bit or controls a loop.

| Program | What the program does | Output |
| --- | --- | --- |
| [First spell](../examples/𓉐/basics/𓂀.maat) | Flip and emit the bit at the origin | `𓏺` |
| [Moving in a loop](../examples/𓉐/loops/𓍯.maat) | Scan two set bits and stop on a clear bit | `𓏺𓏺𓂜` |
| [Nested loops](../examples/𓉐/loops/𓃀𓏏.maat) | Start left of the origin, read consecutive bits and clear them | `𓏺𓏺𓂜𓂜` |

## Fibonacci numbers

The Fibonacci and sorting programs use unary output. Count each `𓏺` as one and end each number at `𓂜`. A lone `𓂜` represents zero. Both Fibonacci programs emit 0, 1, 1, 2, 3, 5, 8, 13, 21, 34.

```sh
./dist/maat examples/𓉐/fibonacci/𓆣𓁟.maat
./dist/maat examples/𓉐/fibonacci/𓆣.maat
```

The [register version](../examples/𓉐/fibonacci/𓆣𓁟.maat) takes 17 lines. Change the number of `𓏺` signs at the end of line 6 to adjust the term count.

The [tape version](../examples/𓉐/fibonacci/𓆣.maat) starts with 0 and 1. Each round emits the first value, then replaces the pair with the second value and their sum. Lines 4–23 contain ten pairs of flip and move-right verses. Add one pair for each extra term.

## Bubble sort

All three programs sort 5, 1, 4, 2, 0, 2 into 0, 1, 2, 2, 4, 5.

```sh
./dist/maat examples/𓉐/bubble-sort/𓍝𓆄.maat
./dist/maat examples/𓉐/bubble-sort/𓍝.maat
./dist/maat examples/𓉐/bubble-sort/𓈗.maat
```

### A spell to bring the gods to their places

The [16-line version](../examples/𓉐/bubble-sort/𓍝𓆄.maat) uses a [stanza](language.md#stanzas) to visit adjacent pairs. The central lines have this meaning in Ma'at.

> From Ra to Hathor, two by two,<br>
> let the gods approach the scales.<br>
> If the first heart outweighs the second,<br>
> let the two exchange their bread.<br>
> If one loaf changes hands, recite again.

Remove the refrain on line 12 to stop after one pass. The result is 1, 4, 2, 0, 2, 5.

### Named registers

The [39-line version](../examples/𓉐/bubble-sort/𓍝.maat) spells out each comparison. Lines 5–9 give offerings to five deities. The fifth register 𓁣 receives none and starts at zero. The five offerings to 𓁦 on line 10 control the pass count.

### Bit tape

The [tape version](../examples/𓉐/bubble-sort/𓈗.maat) stores six values. Each value occupies five data bits, with that many consecutive ones starting at the left. Each pass compares adjacent values from left to right. When only the left bit is set, the program moves it to the right. This leaves the smaller value on the left and the larger on the right. Each pass compares one fewer pair.

To change the input, replace lines 4–125 with six blocks from the table in any order. Repetitions are allowed. Keep the first three lines and everything from the original line 126 onward.

| Value | 0 | 1 | 2 | 3 | 4 | 5 |
| --- | --- | --- | --- | --- | --- | --- |
| Original lines | 88–105 | 27–45 | 68–87 | 46–67 except line 62 | 46–67 | 4–26 |

## Temple offerings

The goal is to maximize the total collected without taking offerings from adjacent altars.

[examples/𓉐/temple-offerings/𓊵.maat](../examples/𓉐/temple-offerings/𓊵.maat) reads the number of altars and then one nonnegative offering count per altar. This example prints `11` by taking 5, 4 and 2 from the first, third and sixth altars.

```sh
printf '6\n5 1 4 2 0 2\n' | ./dist/maat examples/𓉐/temple-offerings/𓊵.maat
```

In PowerShell, use the same input on one line.

```powershell
'6 5 1 4 2 0 2' | ./dist/maat.exe examples/𓉐/temple-offerings/𓊵.maat
```

Ra 𓁚 holds the best total skipping the current altar and Thoth 𓁟 the best total taking it. Anubis 𓁢 adds the new offering to Ra's previous value, since taking this altar requires skipping the preceding one. Ra keeps the larger of the two previous totals and Thoth receives Anubis's new total. The larger final total wins. Ma'at 𓁦 counts the remaining altars. The program makes one pass using four registers.

## Calling sibling files

The [entry file](../examples/𓉐/modules/𓂀𓏽.maat) reads a number and calls [𓏽.maat](../examples/𓉐/modules/𓏽.maat). Its two [calls](language.md#calling-another-file) to [𓏻.maat](../examples/𓉐/modules/𓏻.maat) double the same register twice. The entry file prints `24` for input `6`.

```sh
./dist/maat --check examples/𓉐/modules/𓂀𓏽.maat
echo 6 | ./dist/maat examples/𓉐/modules/𓂀𓏽.maat
```

## Weighing the heart over HTTP

[The HTTP spell](../examples/𓉐/http/𓄣𓆄.maat) implements a small HTTP server in Ma'at using [text and TCP streams](language.md#text-and-tcp-streams). Keep its [TCP listener](../examples/𓉐/http/𓉐.maat), [200 headers](../examples/𓉐/http/𓏻𓂜𓂜.maat) and [400 response](../examples/𓉐/http/𓏽𓂜𓂜.maat) in the same folder. Build Ma'at once, then check the program and start the server from the repository root. Restart the server to pick up edits to any spell.

```sh
go build -o dist/ ./cmd/maat
./dist/maat --check examples/𓉐/http/𓄣𓆄.maat
./dist/maat examples/𓉐/http/𓄣𓆄.maat
```

Open [the scales](http://127.0.0.1:8080/weigh/3/5) in a browser or run these requests in a second terminal. In PowerShell, use `curl.exe`. Stop the server with Ctrl+C.

```sh
curl http://127.0.0.1:8080/weigh/3/5
curl http://127.0.0.1:8080/weigh/7/5
curl -d "19 23" http://127.0.0.1:8080/add
```

`GET /weigh/{heart}/{feather}` takes two weights of 1 to 256 decimal digits each. The response is a single [unary number](language.md#named-registers) with no trailing newline.

| Heart | Feather | Response | Meaning |
| --- | --- | --- | --- |
| 3 | 5 | `𓏺𓂜` | The heart is lighter. |
| 5 | 5 | `𓏺𓂜` | The scales balance. |
| 7 | 5 | `𓂜` | The heart is heavier. |

The spell handles one request per connection. It accepts HTTP/1.0 and HTTP/1.1 request lines and sends HTTP/1.1 responses with `Connection: close`. This is a local example with a limited HTTP grammar. It expects literal paths without percent decoding and a fixed-length body of at most 4096 bytes. It rejects transfer encodings and duplicate content lengths.

| Lines | What the spell does |
| --- | --- |
| 5 | Select the sibling listener `𓉐.maat` and loopback port 8080 |
| 6–15 | Split the request line into method, target and version. Discard the query string and check the version. |
| 16–52 | Read headers until the blank line. Parse the content length, check the size and read exactly that many bytes. |
| 53–71 | Handle `POST /add`. Split the body into two decimal integers and return their sum. The last request above gives `42` followed by a newline. |
| 72–86 | Handle `GET /` and return `𓏺𓂜`. HEAD omits the body. |
| 87–117 | Match the `/weigh/` prefix and split the weights. Thoth 𓁟 loses his offering if the heart in Anubis 𓁢 outweighs the feather in Ma'at 𓁦. Write the status line and headers, then Thoth's unary tally for GET. |
| 118–119 | Send a 404 response for any other path |

To run the protocol without a socket, copy the service to `𓄣.maat` in the repository root along with the two response helpers. Remove line 5 from `𓄣.maat`. The same program now reads a request from stdin and writes the complete response to stdout.

```sh
printf 'GET /weigh/3/5 HTTP/1.1\r\nHost: localhost\r\n\r\n' | ./dist/maat 𓄣.maat
```

### Test the service

The [TCP suite](../examples/𓉐/http/𓍝𓉐.maat) runs 19 cases on a temporary loopback port. The [offline suite](../examples/𓉐/http/𓍝𓏛.maat) runs seven cases against the same code in memory. Both compare complete response bytes including the CRLF pairs. Neither needs a running server or a copy of the source.

```sh
./dist/maat examples/𓉐/http/𓍝𓉐.maat
./dist/maat examples/𓉐/http/𓍝𓏛.maat
```

The repository test command `go test ./...` also discovers and runs [Ma'at test suites](language.md#testing-another-spell).
