# Fibonacci numbers

[中文逐行翻译](#圣书体逐行中译)

[𓇳.maat](𓇳.maat) prints the first ten Fibonacci numbers. One weighing does all the arithmetic.

> The heart: the silence of sun, sun, sun.<br>
> The feather: the silence of sun, I have not said night, sun.

Each number is the silence between two sunrises. The silence across the last three sunrises is the sum of the last two numbers, and the next sunrise waits exactly that long.

## Run

From this folder with Go 1.22 or later, run

```sh
go run ../../../cmd/maat ./𓇳.maat
```

Each line of output is one numeral: 𓄤 𓏺 𓏺 𓏻 𓏼 𓏾 𓐁 𓎆𓏼 𓎇𓏺 𓎈𓏽, or 0 1 1 2 3 5 8 13 21 34.

| Breath of the sunrise | 1 | 2 | 4 | 6 | 9 | 13 | 19 | 28 | 42 | 64 | 99 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Silence before it | | 0 | 1 | 1 | 2 | 3 | 5 | 8 | 13 | 21 | 34 |

Night falls in breath 101. The next sunrise was due in breath 155, but the denial "I have not said night" has become false, so it never comes. Change 𓍢 (100) on line 4 to 𓆼 (1000) and night comes later, after fourteen numbers instead of ten.

[All examples](../../../.docs/examples.md) · [Feathers](../../../.docs/language.md#feathers)

## 圣书体逐行中译

译文按 [Ma'at 语言规范](../../../.docs/language.md)解读。王名圈里的是名字，两个名字之间的沉默就是数。“心”是已经听过的沉默，“羽毛”是必须与它一样长的沉默。

**第 1 行**　𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦<br>
抵达双重真理之殿时，应当诵读这些话。

**第 2 行**　𓆓𓂧𓌃𓇋𓈖𓍹𓇼𓍺𓍹𓇳𓍺𓍹𓇳𓍺𓏺𓍹𓇳𓍺<br>
诵念：黎明，日，日，一息，日。前三次日出之间的沉默是 0 和 1，数列由此开始。

**第 4 行**　𓄣𓎼𓂋𓀁𓈖𓍢<br>
心：百息的沉默。

**第 5 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇼𓍺𓍹𓇰𓍺<br>
羽毛：黎明与夜之间的沉默。夜在第 101 息降临。

**第 7 行**　𓄣𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓍹𓇳𓍺𓍹𓇳𓍺<br>
心：日、日、日之间的沉默，也就是最近两段沉默之和。

**第 8 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓂜𓆓𓂧𓀀𓍹𓇰𓍺𓍹𓇳𓍺<br>
羽毛：日与日之间的沉默，我未曾说“夜”。下一次日出要等同样久；这期间夜若降临，否认便成了谎言，日不再升起。

**第 10 行**　𓄣𓎼𓂋𓀁𓈖𓄤<br>
心：圆满的沉默。

**第 11 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓏞𓁟𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓍹𓇳𓍺<br>
羽毛：日之后的沉默，托特记下日与日之间的沉默。从第二次日出起，每次写下一个数。

**第 13 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽<br>
我是纯洁的，四遍。
