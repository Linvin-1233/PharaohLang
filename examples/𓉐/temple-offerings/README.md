# Temple offerings

[中文逐行翻译](#圣书体逐行中译)

[𓊵.maat](𓊵.maat) finds the largest total you can collect from a row of altars if you must skip at least one altar between any two you take. The speaker of [spell 125](https://www.ucl.ac.uk/museums-static/digitalegypt/literature/religious/bd125a.html) swears, "I have not reduced the offerings in the temples."

## Run

From this folder with Go 1.22 or later, pass the number of altars followed by one number per altar. Spaces and line breaks both separate numbers.

```sh
echo 6 5 1 4 2 0 2 | go run ../../../cmd/maat ./𓊵.maat
```

The first `6` is the count. Taking altars 1, 3 and 6 gives 5 + 4 + 2, so the poem prints 𓎆𓏺, which is 11. An input of `0` means there are no altars and prints 𓄤.

## How the poem chooses

The poem hears each offering once. It keeps two possible totals for the current altar.

| Choice | Silence of | How it changes |
| --- | --- | --- |
| Leave | door 𓉿, setting aside 𓎝 | The larger of the two previous totals. Both arrive as 𓎝 and the later arrival is the one remembered. |
| Take | hall 𓉐, stairs 𓊍, offering 𓊵 | The previous leave total, then this offering, one silence after the other |

The silence of front 𓄂 and back 𓄖 counts the altars still to come after the current one. When both fall in one breath none are left, night comes, and the two totals arrive once more as 𓎟. The later arrival is the answer.

[All examples](../../../.docs/examples.md) · [Ways of saying things](../../../.docs/language.md#ways-of-saying-things)

## 圣书体逐行中译

译文按 [Ma'at 语言规范](../../../.docs/language.md)解读。王名圈里的是名字，两个名字之间的沉默就是数。“心”是已经听过的沉默，“羽毛”是必须与它一样长的沉默。

**第 1 行**　𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦<br>
抵达双重真理之殿时，应当诵读这些话。

**第 2 行**　𓆓𓂧𓌃𓇋𓈖𓍹𓉿𓍺𓍹𓎝𓍺𓍹𓉐𓍺𓍹𓊍𓍺𓍹𓊵𓍺𓍹𓇼𓍺𓍹𓄂𓍺<br>
诵念：门，搁置，殿，阶，供品，黎明，首。两种方案的总数都从 0 开始。

**第 4 行**　𓄣𓎼𓂋𓀁𓄔𓅓𓈖𓀀<br>
心：我听见的沉默。

**第 5 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇼𓍺𓍹𓄖𓍺<br>
羽毛：黎明与尾之间的沉默。读入祭坛数。首占去黎明后的一息，所以首尾之间少 1；若没有祭坛，首尾同息。

**第 6 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓌃𓍺𓍹𓊵𓍺𓎛𓈖𓂝𓍹𓎛𓋴𓃀𓍺<br>
羽毛：呼唤与供品之间的沉默；计数随供品同来。读入这一座的供品数。

**第 8 行**　𓄣𓎼𓂋𓀁𓈖𓍹𓄂𓍺𓍹𓄖𓍺<br>
心：首与尾之间的沉默。

**第 9 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓎛𓋴𓃀𓍺𓍹𓄖𓍺<br>
羽毛：计数与尾之间的沉默。

**第 11 行**　𓄣𓎼𓂋𓀁𓈖𓍹𓉿𓍺𓍹𓎝𓍺<br>
心：门与搁置之间的沉默。

**第 12 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓉿𓍺𓍹𓎝𓍺𓎛𓈖𓂝𓍹𓏛𓍺<br>
羽毛：门与搁置之间的沉默；书卷同来，另存一份旧总数。

**第 13 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇰𓍺𓍹𓎟𓍺𓎛𓈖𓂝𓍹𓇹𓍺<br>
羽毛：夜与主之间的沉默；月同来。

**第 15 行**　𓄣𓎼𓂋𓀁𓈖𓍹𓉐𓍺𓍹𓊍𓍺𓍹𓊵𓍺<br>
心：殿、阶、供品之间的沉默。

**第 16 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓉿𓍺𓍹𓎝𓍺<br>
羽毛：门与搁置之间的沉默。两次“搁置”以较晚的为准，也就是较大的总数。

**第 17 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓏛𓍺𓍹𓉐𓍺<br>
羽毛：书卷与殿之间的沉默。等到这里，两个旧总数都已到齐。

**第 18 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇰𓍺𓍹𓎟𓍺<br>
羽毛：夜与主之间的沉默。同样以较晚的为准。

**第 19 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓇹𓍺𓍹𓂀𓍺<br>
羽毛：月与眼之间的沉默。等两个总数到齐才睁眼。

**第 21 行**　𓄣𓎼𓂋𓀁𓈖𓍹𓉿𓍺𓍹𓏛𓍺<br>
心：门与书卷之间的沉默。

**第 22 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓉐𓍺𓍹𓊍𓍺𓎛𓈖𓂝𓍹𓌃𓍺<br>
羽毛：殿与阶之间的沉默；呼唤同来。取这一座，只能接在搁置上一座的总数之后。

**第 24 行**　𓄣𓎼𓂋𓀁𓈖𓄤<br>
心：圆满的沉默。

**第 25 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓎛𓋴𓃀𓍺𓍹𓄂𓍺<br>
羽毛：计数之后便是首。

**第 26 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓄖𓍺𓂜𓆓𓂧𓀀𓍹𓄂𓍺𓍹𓉿𓍺<br>
羽毛：尾至而我未曾说“首”，之后便是门。还有祭坛，再走一轮。

**第 27 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓄖𓍺𓎛𓈖𓂝𓍹𓄂𓍺𓍹𓇰𓍺<br>
羽毛：尾与首同息，之后便是夜。祭坛已尽。

**第 28 行**　𓆄𓎼𓂋𓀁𓈖𓍹𓂀𓍺𓏞𓁟𓎼𓂋𓀁𓈖𓍹𓇰𓍺𓍹𓎟𓍺<br>
羽毛：眼睁开之后，托特记下夜与主之间的沉默。

**第 30 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽<br>
我是纯洁的，四遍。
