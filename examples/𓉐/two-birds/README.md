# Two birds

[中文逐行翻译](#圣书体逐行中译)

A heron 𓅣 and an ibis 𓅞 each call in a rhythm of their own. Both poems listen for the breaths in which the rhythms fall together. The heron is the *benu*, the phoenix whose purity the speaker claims in [spell 125](https://www.ucl.ac.uk/museums-static/digitalegypt/literature/religious/bd125a.html). The ibis is the bird of Thoth.

| File | What it does |
| --- | --- |
| [𓅣𓅞.maat](𓅣𓅞.maat) | Counts thirty sunrises. The heron calls at every third and the ibis at every fifth, so this is FizzBuzz without a division or a remainder. |
| [𓊡.maat](𓊡.maat) | Reads two numbers and writes how many breaths pass until both birds call at once, their least common multiple. |

## Run

From this folder with Go 1.22 or later, run

```sh
go run ../../../cmd/maat ./𓅣𓅞.maat
echo 6 8 | go run ../../../cmd/maat ./𓊡.maat
```

The first poem prints 𓏺, 𓏻, 𓅣, 𓏽, 𓅞 and so on, one per line, with 𓅣𓅞 at 15 and 30. The second prints 𓎇𓏽, which is 24.

## How the poems work

In 𓅣𓅞.maat the heron rests for two breaths between calls and the ibis for four. The sun rises in every breath. Four feathers cover what can be heard at a sunrise: both birds, one of them, or neither. When neither calls, Thoth writes the silence since dawn, which is the number of the sunrise.

In 𓊡.maat the silence of ripple and fish is one less than the first number, and the silence of reed and frog is one less than the second. A bird that keeps such a silence calls every 6 or every 8 breaths. Both leave on the same wind. When they meet, Thoth writes the silence since the frog and night quiets them.

Both numbers must be at least 1. If one of them is 0, its bird never takes wing and the other one calls for it forever.

[All examples](../../../.docs/examples.md) · [Hearing](../../../.docs/language.md#hearing)

## 圣书体逐行中译

译文按 [Ma'at 语言规范](../../../.docs/language.md)解读。王名圈里的是名字，两个名字之间的沉默就是数。“心”是已经听过的沉默，“羽毛”是必须与它一样长的沉默。

### 鹭与鹮数日出

**第 1 行**　𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦<br>
抵达双重真理之殿时，应当诵读这些话。

**第 2 行**　𓆓𓂧𓌃𓇋𓈖𓍹𓇼𓍺𓍹𓅣𓍺𓎛𓈖𓂝𓍹𓅞𓍺𓍹𓇳𓍺<br>
诵念：黎明，鹭与鹮同鸣，日。

**第 4 行**　𓄣𓎼𓂋𓀁𓈖𓎈<br>
心：三十息的沉默。

**第 5 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇼𓍺𓍹𓇰𓍺<br>
羽毛：黎明与夜之间的沉默。

**第 7 行**　𓄣𓎼𓂋𓀁𓈖𓏻<br>
心：两息的沉默。

**第 8 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓅣𓍺𓂜𓆓𓂧𓀀𓍹𓇰𓍺𓍹𓅣𓍺<br>
羽毛：鹭与鹭之间的沉默，我未曾说“夜”。鹭每三息鸣一声，直到夜降临。

**第 10 行**　𓄣𓎼𓂋𓀁𓈖𓏽<br>
心：四息的沉默。

**第 11 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓅞𓍺𓂜𓆓𓂧𓀀𓍹𓇰𓍺𓍹𓅞𓍺<br>
羽毛：鹮与鹮之间的沉默，我未曾说“夜”。鹮每五息鸣一声，直到夜降临。

**第 13 行**　𓄣𓎼𓂋𓀁𓈖𓄤<br>
心：圆满的沉默。

**第 14 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓂜𓆓𓂧𓀀𓍹𓇰𓍺𓍹𓇳𓍺<br>
羽毛：日与日之间的沉默，我未曾说“夜”。每一息都有日出，直到夜降临。

**第 15 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓎛𓈖𓂝𓍹𓅣𓍺𓎛𓈖𓂝𓍹𓅞𓍺𓏞𓁟𓂋𓆓𓂧𓅣𓅞<br>
羽毛：日出时鹭与鹮同鸣，托特写下：𓅣𓅞。

**第 16 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓎛𓈖𓂝𓍹𓅣𓍺𓂜𓆓𓂧𓀀𓍹𓅞𓍺𓏞𓁟𓂋𓆓𓂧𓅣<br>
羽毛：日出时鹭鸣，我未曾说“鹮”，托特写下：𓅣。

**第 17 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓎛𓈖𓂝𓍹𓅞𓍺𓂜𓆓𓂧𓀀𓍹𓅣𓍺𓏞𓁟𓂋𓆓𓂧𓅞<br>
羽毛：日出时鹮鸣，我未曾说“鹭”，托特写下：𓅞。

**第 18 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓂜𓆓𓂧𓀀𓍹𓅣𓍺𓂜𓆓𓂧𓀀𓍹𓅞𓍺𓏞𓁟𓎼𓂋𓀁𓈖𓍹𓇼𓍺𓍹𓇳𓍺<br>
羽毛：日出时，我未曾说“鹭”，也未曾说“鹮”，托特记下黎明与日之间的沉默，也就是第几次日出。

**第 20 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽<br>
我是纯洁的，四遍。

### 风起之后，两鸟何时同鸣

**第 1 行**　𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦<br>
抵达双重真理之殿时，应当诵读这些话。

**第 2 行**　𓆓𓂧𓌃𓇋𓈖𓍹𓇼𓍺𓍹𓈗𓍺<br>
诵念：黎明，涟漪。

**第 4 行**　𓄣𓎼𓂋𓀁𓄔𓅓𓈖𓀀<br>
心：我听见的沉默。

**第 5 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇼𓍺𓍹𓆛𓍺<br>
羽毛：黎明与鱼之间的沉默。这是第一个数；涟漪比黎明晚一息，所以涟漪与鱼之间少 1。

**第 6 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓆛𓍺𓍹𓆏𓍺<br>
羽毛：鱼与蛙之间的沉默。这是第二个数。

**第 8 行**　𓄣𓎼𓂋𓀁𓈖𓍹𓈗𓍺𓍹𓆛𓍺<br>
心：涟漪与鱼之间的沉默。

**第 9 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓊡𓍺𓍹𓅣𓍺<br>
羽毛：风与鹭之间的沉默。

**第 10 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓅣𓍺𓂜𓆓𓂧𓀀𓍹𓇰𓍺𓍹𓅣𓍺<br>
羽毛：鹭与鹭之间的沉默，我未曾说“夜”。

**第 12 行**　𓄣𓎼𓂋𓀁𓈖𓍹𓇏𓍺𓍹𓆏𓍺<br>
心：芦苇与蛙之间的沉默。

**第 13 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓊡𓍺𓍹𓅞𓍺<br>
羽毛：风与鹮之间的沉默。

**第 14 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓅞𓍺𓂜𓆓𓂧𓀀𓍹𓇰𓍺𓍹𓅞𓍺<br>
羽毛：鹮与鹮之间的沉默，我未曾说“夜”。

**第 16 行**　𓄣𓎼𓂋𓀁𓈖𓄤<br>
心：圆满的沉默。

**第 17 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓆛𓍺𓍹𓇏𓍺<br>
羽毛：鱼之后便是芦苇。芦苇与蛙之间因此也少 1。

**第 18 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓆏𓍺𓍹𓊡𓍺<br>
羽毛：蛙之后便是风。两鸟同时启程。

**第 19 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓅣𓍺𓎛𓈖𓂝𓍹𓅞𓍺𓂜𓆓𓂧𓀀𓍹𓇰𓍺𓍹𓇰𓍺<br>
羽毛：鹭与鹮同鸣，我未曾说“夜”，之后便是夜。

**第 20 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓅣𓍺𓎛𓈖𓂝𓍹𓅞𓍺𓂜𓆓𓂧𓀀𓍹𓇰𓍺𓏞𓁟𓎼𓂋𓀁𓈖𓍹𓆏𓍺𓍹𓅣𓍺<br>
羽毛：鹭与鹮同鸣，我未曾说“夜”，托特记下蛙与鹭之间的沉默，也就是最小公倍数。

**第 22 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽<br>
我是纯洁的，四遍。
