# Fibonacci numbers

[中文逐行翻译](#圣书体逐行中译)

[𓇳.maat](𓇳.maat) prints the first ten Fibonacci numbers. One simile does all the arithmetic.

> Like the silence of sun, sun, sun<br>
> is the silence of sun, no night, sun.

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

Night falls in breath 101 and breaks the promise of the next sunrise, which was due in breath 155. Change 𓍢 (100) on line 3 to 𓆼 (1000) and night comes later, after fourteen numbers instead of ten.

[All examples](../../../.docs/examples.md) · [Answers](../../../.docs/language.md#answers)

## 圣书体逐行中译

译文按 [Ma'at 语言规范](../../../.docs/language.md)解读。圆圈里的是名字，两个名字之间的沉默就是数。

**第 1 行**　𓄂𓏏𓂝𓅓𓍹𓇼𓍺𓍹𓇳𓍺𓍹𓇳𓍺𓏺𓍹𓇳𓍺<br>
开篇：黎明，日，日，一息，日。前三次日出之间的沉默是 0 和 1，数列由此开始。

**第 3 行**　𓏇𓇋𓎼𓂋𓀁𓈖𓍢<br>
如百息的沉默，

**第 4 行**　𓎼𓂋𓀁𓈖𓍹𓇼𓍺𓍹𓇰𓍺<br>
便是黎明与夜之间的沉默。夜在第 101 息降临。

**第 6 行**　𓏇𓇋𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓍹𓇳𓍺𓍹𓇳𓍺<br>
如日、日、日之间的沉默，也就是最近两段沉默之和，

**第 7 行**　𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓂜𓈖𓍹𓇰𓍺𓍹𓇳𓍺<br>
便是日与日之间的沉默，其间夜未降临。下一次日出要等同样久；夜若先到，日便不再升起。

**第 9 行**　𓏇𓇋𓎼𓂋𓀁𓈖𓄤<br>
如圆满的沉默，

**第 10 行**　𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓏞𓁟𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓍹𓇳𓍺<br>
日出之后，托特记下日与日之间的沉默。从第二次日出起，每次写下一个数。

**第 12 行**　𓇋𓅱𓆑𓊪𓅱<br>
至此而终。
