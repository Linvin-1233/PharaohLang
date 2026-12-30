# Ma'at language specification

[Getting started](getting-started.md) · [Examples](examples.md)

## The idea

> I am come here to testify truth, to place the balance in its levels within the land of silence.

*Book of the Dead, [spell 125](https://www.ucl.ac.uk/museums-static/digitalegypt/literature/religious/bd125c.html), papyrus of Nu*

A Ma'at program is a poem that weighs silences. Names are spoken in time, breath after breath. **A number is a silence**: the breaths that pass between one name and another. Nothing else holds a value.

Each stanza is a pair of scales. Its first verse lays a heart 𓄣 in one pan, a silence that has already been heard. The verses below it lay feathers 𓆄 in the other pan, silences that must weigh the same. Reciting the poem means keeping the scales level. When a feather has lasted exactly as long as its heart, the name that ends it is spoken.

```text
𓄣𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓍹𓇳𓍺𓍹𓇳𓍺    The heart: the silence of sun, sun, sun
𓆄𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓍹𓇳𓍺         The feather: the silence of sun, sun
```

The silence across the last three sunrises is the sum of the last two silences. The silence until the next sunrise equals it. If the first two silences last 0 and 1 breaths, the ones that follow last 1, 2, 3, 5 and 8. This one weighing is the whole computation.

A poem has no variables to assign, no branches, no loops, no procedures and no order of execution. It says how long a silence lasts, which names fall in the same breath, which names are denied and which return.

### Where the words come from

The frame and most of the words come from spell 125 of the Book of the Dead, the judgement in the Hall of the Two Truths. The [title, the recitation and the declaration of purity](https://www.ucl.ac.uk/museums-static/digitalegypt/literature/religious/bd125a.html), "I have heard" and "together with" stand in the papyrus of Nu (British Museum EA 10477). "I have not said" opens one of the [forty-two denials](https://www.ucl.ac.uk/museums-static/digitalegypt/literature/religious/bd125b.html) in the papyrus of Maiherperi. The heart, the feather and Thoth with his pen belong to the picture of the weighing that goes with the spell. Zero is *nfr*, "beautiful, complete", which scribes wrote for a [balance of zero](https://math.buffalo.edu/mad/Ancient-Africa/mad_ancient_egypt_zero.html).

Ma'at fixes one spelling for every word and gives the words their computational meaning. The verses of heart and feather are stylized. They are not a quotation from the spell.

## Source files

- Use Egyptian hieroglyphs in U+13000 through U+1342F for the file stem and `.maat` for the extension. Parent directories are unrestricted.
- Use UTF-8 without a BOM and LF or CRLF line breaks. A final newline is optional.
- Every line is one verse or blank. Spaces, comments, formatting controls and all characters outside U+13000 through U+1342F are errors.

## Structure

| Verse | Begins with | Sense |
| --- | --- | --- |
| Title, the first line | 𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦 | What is said on reaching the Hall of the Two Truths |
| [Recitation](#recitation), the next verse | 𓆓𓂧𓌃𓇋𓈖 | Words spoken by ... |
| [Heart](#hearts), the first verse of a stanza | 𓄣𓎼𓂋𓀁 | The heart: the silence ... |
| [Feather](#feathers), one or more under each heart | 𓆄𓎼𓂋𓀁𓈖 | The feather: the silence of ... |
| Declaration of purity, the last line | 𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽 | I am pure, four times |

A poem has one title, one recitation, any number of stanzas and one declaration of purity. A text without its declaration is incomplete and is rejected.

Blank lines may stand between these parts and between stanzas. A blank line ends a stanza, so it cannot separate a heart from its first feather, and a feather cannot follow it. Nothing stands before the title or after the declaration, not even a blank line.

## Words

| Hieroglyphs | Transliteration | Sense |
| --- | --- | --- |
| 𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦 | ḏdt ḫft sprt r wsḫt nt mꜣꜥty | what is said on reaching the Hall of the Two Truths |
| 𓆓𓂧𓌃𓇋𓈖 | ḏd-mdw in | words spoken by |
| 𓄣 | ib | heart |
| 𓆄 | mꜣꜥt | feather |
| 𓎼𓂋𓀁 | gr | silence |
| 𓈖 | n | of |
| 𓄔𓅓𓈖𓀀 | sḏm.n.i | that I have heard |
| 𓎛𓈖𓂝 | ḥnꜥ | together with |
| 𓂜𓆓𓂧𓀀 | n ḏd.i | I have not said |
| 𓏞𓁟 | sẖꜣ Ḏḥwty | Thoth writes |
| 𓂋𓆓𓂧 | r-ḏd | saying |
| 𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽 | iw.i wꜥb.kwi sp fd | I am pure, four times |

No word is the beginning of another word, and none begins like a name or a numeral.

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

### Recitation

After 𓆓𓂧𓌃𓇋𓈖 come the names that nobody has to call: chords, with an optional numeral between two of them. The first chord is spoken in breath 0. Each later chord follows the previous one after that many breaths of silence, or in the very next breath if no numeral is written. 𓆓𓂧𓌃𓇋𓈖𓍹𓇳𓍺𓏼𓍹𓇰𓍺 speaks the sun in breath 0 and the night in breath 4, three silent breaths later. A numeral cannot stand first or last, because a silence lies between two names.

The names of the recitation are heard like any others, and feathers that listen for them take them up.

### The silence of a phrase

A phrase is a sequence of two or more names. Its silence is measured on the most recent time it was heard, looking back from the present breath *t*.

1. For the last name, take the latest breath up to and including *t* in which it was spoken.
2. For each earlier name, take the latest breath in which it was spoken that is strictly before the breath taken for the name after it.
3. The silence is the number of breaths between consecutive names, added up. A name spoken in the very next breath leaves a silence of 0.

If any name was not found, the phrase has not been heard and has no silence.

The breaths of the phrase's own names are not counted, so 𓍹𓇳𓍺𓍹𓇳𓍺𓍹𓇳𓍺 adds two silences exactly. The breath of a name that the phrase leaves out counts as silence. The sun and the night above have a silence of 3 whether or not some other name was spoken in breath 2.

## Hearts

The first verse of a stanza lays the silence on the scales that its feathers must equal.

| Verse | The silence |
| --- | --- |
| 𓄣𓎼𓂋𓀁𓈖 + numeral | That many breaths. With 𓄤 the feather ends in the next breath. |
| 𓄣𓎼𓂋𓀁𓈖 + phrase | The [silence of the phrase](#the-silence-of-a-phrase). |
| 𓄣𓎼𓂋𓀁𓄔𓅓𓈖𓀀 | The next number [heard from the listener](#hearing). |

## Feathers

A feather is 𓆄𓎼𓂋𓀁𓈖 followed by three parts: the call, which is the chord it listens for; any number of denials, each 𓂜𓆓𓂧𓀀 and a name; and the answer at the end of the silence, which is a chord to speak or [something for Thoth to write](#writing).

```text
𓆄𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓂜𓆓𓂧𓀀𓍹𓇰𓍺𓍹𓇳𓍺    The feather: the silence of sun, I have not said night, sun
```

**Weighing.** In every breath *c* where all names of the call are spoken, no denied name is spoken and the heart's silence *v* is known, a weighing begins. It ends in breath *c* + *v* + 1, when the answer comes. Exactly *v* breaths lie between the call and the answer.

**False denial.** A denied name must also stay unspoken while the silence lasts. If it is spoken in any breath after *c* and before *c* + *v* + 1, the denial has become false, the Devourer takes the heart and no answer comes. A name spoken in breath *c* + *v* + 1 itself is too late to make the denial false.

Every silence that a weighing needs is measured in breath *c*, including the names spoken in *c*, and does not change afterwards. A feather that listens for the sun begins a new weighing each time the sun is spoken. Weighings that began earlier go on.

### Writing

| After 𓏞𓁟 | What is written when the silence ends |
| --- | --- |
| 𓎼𓂋𓀁 | The silence of the heart, as a numeral |
| 𓎼𓂋𓀁𓈖 + phrase | The silence of the phrase, as a numeral. If the phrase has not been heard, no weighing begins. |
| 𓂋𓆓𓂧 + one or more signs | Those signs, up to the end of the line |

One breath is one line of output. Whatever is written in the same breath shares a line, separated by single spaces, with the weighing that began earliest first. Each line ends with LF and is written out as soon as its breath is over, so a poem that never ends still shows what it has said.

### Hearing

A stanza that begins with 𓄣𓎼𓂋𓀁𓄔𓅓𓈖𓀀 listens to standard input. Each weighing takes the next number. Numbers are separated by whitespace and written in decimal digits or as numerals. Any other word ends the recitation with an error.

A feather takes a number only when nothing else keeps its weighing from beginning. When no number is left, nothing is heard and no weighing begins. A refrain that waits for what it hears therefore stops by itself at the end of the input.

### The end

The poem ends when the recitation is over, nothing is left on the scales and only silence remains. A poem with an unbroken refrain never ends.

## Order

The poet is free to arrange a poem for the ear. Verses can be rearranged within a stanza, as long as the heart stays first, and stanzas can be rearranged within a poem. The same names are still spoken in the same breaths.

The order of the text matters only among weighings that begin in the same breath, and only in two ways. Earlier verses write first. Earlier verses also [hear](#hearing) first, so exchanging two different feathers that listen in the same breath exchanges their numbers, and the poem may go another way. If the input ends between them, the later one hears nothing.

## Ways of saying things

The glosses abbreviate verses. `heart A B` is a heart, `heart 0` uses a numeral, and `A with B, not C → D` is a feather. Capitals stand for names.

**Keep a number.** The silence of `A B` is remembered until `B` is spoken again.

**Repeat until.** `heart 5` over `SUN, not NIGHT → SUN` speaks the sun every sixth breath until night falls.

**Add.** One silence after another. The silence of `GO M C` is *a* + *b*. The silence of `GO C` leaves out `M`, counts its breath and is one longer.

```text
heart A A'
  GO → M
heart B B'
  M → C
```

**Count down.** `A` follows `TICK` at once and `B` follows after the old silence, so the new silence is one breath shorter. When none is left, both names fall in the same breath.

```text
spoken by A 5 B
heart 0
  B, not A → TICK
  TICK → A
  A with B → DONE
heart A B
  TICK → B
```

**Larger and smaller.** Let both silences end in the same name. After both have ended, the silence of `GO W` is the larger one, because the later arrival is the most recent. If the first arrival makes the other denial false, it is the smaller one.

```text
heart A A'
  GO → W          smaller: GO, not W → W
heart B B'
  GO → W          smaller: GO, not W → W
```

**Compare.** Let two names race and deny each other. `P` alone means *a* < *b*, `Q` alone means *b* < *a*, and both in one breath mean they are equal.

```text
heart A A'
  GO, not Q → P
heart B B'
  GO, not P → Q
```

Two things to watch for:

- A denial is tested only while its own silence lasts. A night that falls once cannot stop a refrain made of several feathers unless the feather on the scales at that moment denies it.
- A weighing outlives the round that began it. In a race, let the winner make the loser's denial false, or the late name will be heard in the next round.

## Computational power

Ma'at is Turing complete. Any [counter machine](https://en.wikipedia.org/wiki/Counter_machine) can be written as a poem verse by verse, and machines with two counters are already universal. The [counter machine test](../internal/maat/counter_test.go) compares translated poems with a direct simulator.

Let a name stand for each state, and let the silence of `X X'` hold counter *x*. The recitation speaks `X n X'` for every counter and then the first state. Each instruction uses its own names `U`, `D` and `E`.

| In state `Q` | Verses |
| --- | --- |
| Add one to *x*, then go to `R` | `heart X X'`: `Q → U`<br>`heart 0`: `Q → X`<br>`heart 1`: `U → X' with R` |
| If *x* is zero go to `Z`, otherwise subtract one and go to `R` | `heart X X'`: `Q → D`<br>`heart 0`: `Q → E`<br>`heart 0`: `D with E → Z`<br>`heart 0`: `E, not D → X`<br>`heart 0`: `D, not E → X' with R` |
| Halt | No feather listens for `Q` |

To add one, `X` falls in breath *q* + 1 and `X'` in *q* + *x* + 3, which leaves *x* + 1 breaths between them. To subtract, `E` marks a silence of zero and `D` the old silence. They meet exactly when *x* is zero. Otherwise `X` falls in *q* + 2 and `X'` in *q* + *x* + 2, which leaves *x* − 1. In both cases the next state is spoken together with `X'`, so it already hears the new value. States that nothing leads to are left out.

Breaths and silences are unbounded integers. An actual recitation is limited by the memory of the host.

## Validation

A poem is checked completely before the first breath. Positions are `line:column`, both counted from 1, with each hieroglyph as one column. The following are errors.

- A character outside U+13000 through U+1342F, reported with its code point
- A missing or misplaced title, recitation or declaration of purity, or anything after the declaration
- A feather without a heart, or a heart without a feather
- An empty, unclosed or nested cartouche
- A phrase of a single name
- A numeral that is not written in its one correct form
- An incomplete verse, or words that do not belong in it
- A name that the poem listens for, measures or denies but that nobody ever speaks
- A name that one feather both listens for and denies

Validation does not determine whether a poem ends.

## Compiler and runtime

The [CLI](../cmd/maat/main.go) asks the [loader](../internal/maat/loader.go) to check the file name and read the source. The [lexer](../internal/maat/compiler/lexer.go) recognizes the signs and words of each verse, and the [parser](../internal/maat/compiler/parser.go) builds a [syntax tree](../internal/maat/compiler/ast.go). The [compiler](../internal/maat/compiler/compiler.go) validates the names in that tree. `--check` stops here.

The [interpreter](../internal/maat/interpreter.go) recites the validated poem. Its [schedule](../internal/maat/schedule.go) jumps straight to the next breath in which a weighing ends and removes a weighing as soon as a denied name is spoken. For each phrase it [remembers](../internal/maat/phrase.go) only the latest hearing of each prefix, so the recitation needs no history of past breaths. Times and silences are arbitrary-precision integers. Each completed line is written before the interpreter waits for input.
