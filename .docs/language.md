# Ma'at language specification

[Getting started](getting-started.md) · [Examples](examples.md)

## The idea

A Ma'at program is a poem about names and the silences between them. Names are spoken in time, breath after breath. **A number is a silence**: the breaths that pass between one name and another. Nothing else holds a value.

The language has one kind of sentence, the simile. Its first line recalls a silence that has already been heard. The lines below it name silences that must be equal to it. Reciting the poem means keeping every simile true by speaking the missing name in the right breath, as a scale is brought level by adding to the lighter pan.

```text
𓏇𓇋𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓍹𓇳𓍺𓍹𓇳𓍺    Like the silence of sun, sun, sun
𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓍹𓇳𓍺         is the silence of sun, sun.
```

The silence across the last three sunrises is the sum of the last two silences. The silence until the next sunrise equals it. If the first two silences last 0 and 1 breaths, the ones that follow last 1, 2, 3, 5 and 8. The simile is the whole computation.

A poem has no variables to assign, no branches, no loops, no procedures and no order of execution. It says how long a silence lasts, which names fall in the same breath, which names stay away and which return.

The wording builds on two Egyptian ideas. Wisdom literature praises the *gr mꜣꜥ*, the [truly silent one](https://www.touregypt.net/instructionofamenemope.htm), whose title joins silence to the root of Ma'at. Scribes wrote *nfr*, "beautiful, complete", for a [balance of zero](https://math.buffalo.edu/mad/Ancient-Africa/mad_ancient_egypt_zero.html). The formulas use attested words in a stylized form that Ma'at fixes. They are not idiomatic Middle Egyptian prose.

## Source files

- Use Egyptian hieroglyphs in U+13000 through U+1342F for the file stem and `.maat` for the extension. Parent directories are unrestricted.
- Use UTF-8 without a BOM and LF or CRLF line breaks. A final newline is optional.
- Every line is one verse or blank. Spaces, comments, formatting controls and all characters outside U+13000 through U+1342F are errors.

## Structure

| Verse | Begins with | Sense |
| --- | --- | --- |
| [Opening](#opening), the first line | 𓄂𓏏𓂝𓅓 | Beginning with ... |
| [Likeness](#likeness), the first line of a stanza | 𓏇𓇋𓎼𓂋𓀁 | Like the silence ... |
| [Answer](#answers), one or more under each likeness | 𓎼𓂋𓀁𓈖 | is the silence of ... |
| Colophon, the last line | 𓇋𓅱𓆑𓊪𓅱 | It has come to its end |

A poem has one opening, any number of stanzas and one colophon. A text without its colophon is incomplete and is rejected. Blank lines may stand between stanzas, after the opening and before the colophon. They cannot separate a likeness from its first answer, and an answer cannot follow a blank line, because a blank line ends the stanza.

## Words

| Hieroglyphs | Transliteration | Sense |
| --- | --- | --- |
| 𓄂𓏏𓂝𓅓 | ḥꜣt-ꜥ m | beginning with |
| 𓏇𓇋 | mj | like |
| 𓎼𓂋𓀁 | gr | silence |
| 𓈖 | n | of |
| 𓄔𓅓𓈖𓀀 | sḏm.n.i | that I have heard |
| 𓎛𓈖𓂝 | ḥnꜥ | together with |
| 𓂜𓈖 | nn | without |
| 𓏞𓁟 | sẖꜣ Ḏḥwty | Thoth writes |
| 𓂋𓆓𓂧 | r-ḏd | saying |
| 𓇋𓅱𓆑𓊪𓅱 | iw.f pw | it has come (to its end) |

The first sign of a word tells it apart from every other word, from a name and from a numeral.

### Names

A name is one or more hieroglyphs inside a cartouche, such as 𓍹𓇳𓍺 or 𓍹𓎛𓋴𓃀𓍺. It may contain any sign except the cartouche signs 𓍹 and 𓍺. Names have no built-in meaning. They are the images the poet chooses.

Names joined by 𓎛𓈖𓂝 fall in the same breath. 𓍹𓅣𓍺𓎛𓈖𓂝𓍹𓅞𓍺 is the heron together with the ibis. This specification calls one name, or several joined this way, a chord.

### Numerals

A numeral has one sign for each decimal place that is not zero, largest place first.

| | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Ones | 𓏺 | 𓏻 | 𓏼 | 𓏽 | 𓏾 | 𓏿 | 𓐀 | 𓐁 | 𓐂 |
| Tens | 𓎆 | 𓎇 | 𓎈 | 𓎉 | 𓎊 | 𓎋 | 𓎌 | 𓎍 | 𓎎 |
| Hundreds | 𓍢 | 𓍣 | 𓍤 | 𓍥 | 𓍦 | 𓍧 | 𓍨 | 𓍩 | 𓍪 |
| Thousands | 𓆼 | 𓆽 | 𓆾 | 𓆿 | 𓇀 | 𓇁 | 𓇂 | 𓇃 | 𓇄 |
| Ten thousands | 𓂭 | 𓂮 | 𓂯 | 𓂰 | 𓂱 | 𓂲 | 𓂳 | 𓂴 | 𓂵 |

- Zero is 𓄤 (*nfr*) and stands alone.
- 𓆐 is 100,000. Repeat it up to nine times: 𓆐𓆐𓏼 is 200,003.
- 𓁨 (Heh, god of millions) multiplies everything written before it by 1,000,000. Standing first, it is one million. 𓏻𓁨𓏼 is 2,000,003 and 𓁨𓁨 is 1,000,000,000,000.

Every number has exactly one spelling: 𓍢𓏽 is 104, and 𓏽𓍢, 𓏺𓏺 or 𓏺𓁨 are errors. Numbers have no upper limit.

## Time and silence

Breaths are counted from 0. Any number of names may be spoken in one breath. Speaking a name twice in the same breath is the same as speaking it once.

### Opening

After 𓄂𓏏𓂝𓅓 come the names that nobody has to call: chords, with an optional numeral between two of them. The first chord is spoken in breath 0. Each later chord follows the previous one after that many breaths of silence, or in the very next breath if no numeral is written. 𓄂𓏏𓂝𓅓𓍹𓇳𓍺𓏼𓍹𓇰𓍺 speaks the sun in breath 0 and the night in breath 4, three silent breaths later. A numeral cannot stand first or last, because a silence lies between two names.

The names of the opening are heard like any others and wake the answers that listen for them.

### The silence of a phrase

A phrase is a sequence of two or more names. Its silence is measured on the most recent time it was heard, looking back from the present breath *t*.

1. For the last name, take the latest breath up to and including *t* in which it was spoken.
2. For each earlier name, take the latest breath in which it was spoken that is strictly before the breath taken for the name after it.
3. The silence is the number of breaths between consecutive names, added up. A name spoken in the very next breath leaves a silence of 0.

If any name was not found, the phrase has not been heard and has no silence.

The breaths of the phrase's own names are not counted, so 𓍹𓇳𓍺𓍹𓇳𓍺𓍹𓇳𓍺 adds two silences exactly. The breath of a name that the phrase leaves out counts as silence. The sun and the night above have a silence of 3 whether or not some other name was spoken in breath 2.

## Likeness

The first verse of a stanza names the silence that its answers must equal.

| Verse | The silence |
| --- | --- |
| 𓏇𓇋𓎼𓂋𓀁𓈖 + numeral | That many breaths. With 𓄤 the answer comes in the next breath. |
| 𓏇𓇋𓎼𓂋𓀁𓈖 + phrase | The [silence of the phrase](#the-silence-of-a-phrase). |
| 𓏇𓇋𓎼𓂋𓀁𓄔𓅓𓈖𓀀 | The next number [heard from the listener](#hearing). |

## Answers

An answer is 𓎼𓂋𓀁𓈖, the chord it listens for, any number of names to be absent (each preceded by its own 𓂜𓈖), and what comes at the end of the silence: a chord to speak or [something for Thoth to write](#writing).

```text
𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓂜𓈖𓍹𓇰𓍺𓍹𓇳𓍺    is the silence of sun, no night, sun
```

**Promise.** In every breath *c* where all names of the chord are spoken, none of the absent names is spoken and the silence *v* of the likeness is known, the answer is promised for breath *c* + *v* + 1. Exactly *v* breaths lie between the call and the answer.

**Broken silence.** The absent names must also stay away while the silence lasts. If one of them is spoken in any breath after *c* and before *c* + *v* + 1, the promise is broken and nothing comes. A name spoken in breath *c* + *v* + 1 itself is too late to break it.

Every silence that a promise needs is measured in breath *c*, including the names spoken in *c*, and does not change afterwards. An answer that listens for the sun makes a new promise each time the sun is spoken. Earlier promises stay in force.

### Writing

| After 𓏞𓁟 | What is written when the silence ends |
| --- | --- |
| 𓎼𓂋𓀁 | The silence of the likeness, as a numeral |
| 𓎼𓂋𓀁𓈖 + phrase | The silence of the phrase, as a numeral. If the phrase has not been heard, the answer is not promised. |
| 𓂋𓆓𓂧 + one or more signs | Those signs, up to the end of the line |

One breath is one line of output. Whatever is written in the same breath shares a line, separated by single spaces, with the earliest promise first. Each line ends with LF and is written out as soon as its breath is over, so a poem that never ends still shows what it has said.

### Hearing

A stanza that begins with 𓏇𓇋𓎼𓂋𓀁𓄔𓅓𓈖𓀀 listens to standard input. Each promise takes the next number. Numbers are separated by whitespace and written in decimal digits or as numerals. Any other word ends the recitation with an error.

An answer takes a number only when nothing else prevents its promise. When no number is left, nothing is heard and nothing is promised. A refrain that waits for what it hears therefore stops by itself at the end of the input.

### The end

The poem ends when no promise is left and only silence remains. A poem with an unbroken refrain never ends.

## Order

The poet is free to arrange a poem for the ear. Verses can be rearranged within a stanza, and stanzas within a poem, and the same names are still spoken in the same breaths.

The order of the text matters only among promises made in the same breath, and only in two ways. Earlier verses write first. Earlier verses also [hear](#hearing) first, so exchanging two different answers that listen in the same breath exchanges their numbers, and the poem may go another way. If the input ends between them, the later one hears nothing.

## Ways of saying things

The glosses abbreviate verses. `like A B` is a likeness, `like 0` uses a numeral, and `A with B, no C → D` is an answer. Capitals stand for names.

**Keep a number.** The silence of `A B` is remembered until `B` is spoken again.

**Repeat until.** `like 5` over `SUN, no NIGHT → SUN` speaks the sun every sixth breath until night falls.

**Add.** One silence after another. The silence of `GO M C` is *a* + *b*. The silence of `GO C` leaves out `M`, counts its breath and is one longer.

```text
like A A'
  GO → M
like B B'
  M → C
```

**Count down.** `A` follows `TICK` at once and `B` follows after the old silence, so the new silence is one breath shorter. When none is left, both names fall in the same breath.

```text
beginning with A 5 B
like 0
  B, no A → TICK
  TICK → A
  A with B → DONE
like A B
  TICK → B
```

**Larger and smaller.** Let both silences end in the same name. After both have ended, the silence of `GO W` is the larger one, because the later arrival is the most recent. If the first arrival breaks the other promise, it is the smaller one.

```text
like A A'
  GO → W          smaller: GO, no W → W
like B B'
  GO → W          smaller: GO, no W → W
```

**Compare.** Let two names race and silence each other. `P` alone means *a* < *b*, `Q` alone means *b* < *a*, and both in one breath mean they are equal.

```text
like A A'
  GO, no Q → P
like B B'
  GO, no P → Q
```

Two things to watch for:

- An absent name is noticed only while the silence that mentions it lasts. A night that falls once cannot stop a refrain made of several answers unless the answer waiting at that moment names it.
- A promise outlives the round that made it. In a race, let the winner break the loser's promise, or the late name will be heard in the next round.

## Computational power

Ma'at is Turing complete. Any [counter machine](https://en.wikipedia.org/wiki/Counter_machine) can be written as a poem verse by verse, and machines with two counters are already universal. The [counter machine test](../internal/maat/counter_test.go) compares translated poems with a direct simulator.

Let a name stand for each state, and let the silence of `X X'` hold counter *x*. The opening speaks `X n X'` for every counter and then the first state. Each instruction uses its own names `U`, `D` and `E`.

| In state `Q` | Verses |
| --- | --- |
| Add one to *x*, then go to `R` | `like X X'`: `Q → U`<br>`like 0`: `Q → X`<br>`like 1`: `U → X' with R` |
| If *x* is zero go to `Z`, otherwise subtract one and go to `R` | `like X X'`: `Q → D`<br>`like 0`: `Q → E`<br>`like 0`: `D with E → Z`<br>`like 0`: `E, no D → X`<br>`like 0`: `D, no E → X' with R` |
| Halt | No answer listens for `Q` |

To add one, `X` falls in breath *q* + 1 and `X'` in *q* + *x* + 3, which leaves *x* + 1 breaths between them. To subtract, `E` marks a silence of zero and `D` the old silence. They meet exactly when *x* is zero. Otherwise `X` falls in *q* + 2 and `X'` in *q* + *x* + 2, which leaves *x* − 1. In both cases the next state is spoken together with `X'`, so it already hears the new value. States that nothing leads to are left out.

Breaths and silences are unbounded integers. An actual recitation is limited by the memory of the host.

## Validation

A poem is checked completely before the first breath. Positions are `line:column`, both counted from 1, with each hieroglyph as one column. The following are errors.

- A character outside U+13000 through U+1342F, reported with its code point
- A missing or misplaced opening or colophon, or anything after the colophon
- An answer without a likeness, or a likeness without an answer
- An empty, unclosed or nested cartouche
- A phrase of a single name
- A numeral that is not written in its one correct form
- An incomplete verse, or words that do not belong in it
- A name that the poem listens for, measures or wants absent but that nobody ever speaks
- A name that one answer wants to be both heard and absent

Validation does not determine whether a poem ends.

## Compiler and runtime

The [CLI](../cmd/maat/main.go) asks the [loader](../internal/maat/loader.go) to
check the file name and read the source. The [lexer](../internal/maat/compiler/lexer.go)
recognizes the signs and words of each verse, and the
[parser](../internal/maat/compiler/parser.go) builds a [syntax tree](../internal/maat/compiler/ast.go).
The [compiler](../internal/maat/compiler/compiler.go) validates the names in
that tree. `--check` stops here.

The [interpreter](../internal/maat/interpreter.go) recites the validated poem.
Its [schedule](../internal/maat/schedule.go) jumps straight to the next breath
with a promise due and removes broken promises as soon as an absent name is
spoken. For each phrase it [remembers](../internal/maat/phrase.go) only the
latest hearing of each prefix, so the recitation needs no history of past
breaths. Times and silences are arbitrary-precision integers. Each completed
line is written before the interpreter waits for input.
