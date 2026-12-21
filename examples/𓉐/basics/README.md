# Flip and print one bit

[中文逐行翻译](#圣书体逐行中译)

[𓂀.maat](𓂀.maat) starts on a zero bit, flips it to one and prints `𓏺` without a trailing newline. It takes no input.

## Run

From this folder with Go 1.22 or later, check the program and then run it.

```sh
go run ../../../cmd/maat --check ./𓂀.maat
go run ../../../cmd/maat ./𓂀.maat
```

A successful check is silent. The second command prints one sign.

## Read the two instructions

The first three lines open the spell and the last four close it. Only two lines change or display the tape.

| Line | Verse | Effect |
| --- | --- | --- |
| 4 | 𓂜𓋴𓌳𓄿𓀀 | Flip the current bit. |
| 5 | 𓂜𓋴𓂋𓅓𓁿𓀀 | Print `𓂜` for zero or `𓏺` for one. |

The head stays at the origin. The [loop examples](../loops/README.md) move the head and test each bit to decide when to stop.

[All examples](../../../.docs/examples.md) · [Tape instructions](../../../.docs/language.md#body)

## 圣书体逐行中译

译文按 [Ma'at 语言规范](../../../.docs/language.md)解读。位带指令先译出祭文中的否认句，再说明读写头在这一行的动作。原点记作第 0 格，向右编号递增。

### 翻转并读出一位

[𓂀.maat](𓂀.maat) 共 9 行。位带上的每一格起初都是 0，读写头停在原点。第 4 行改变这一格，第 5 行把它读出来。

**第 1 行**　𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦<br>
抵达双重真理之殿时，应当诵读这些话。这是全篇的题名。

**第 2 行**　𓆓𓂧𓌃𓇋𓈖𓏌𓅱𓀀<br>
努诵念以下言辞。此行点明诵者。

**第 3 行**　𓇋𓈖𓆓𓁷𓎡𓊹𓉻𓎟𓐙𓂝𓏏𓏭𓁦𓁦<br>
向你致敬，伟大的神，双重真理之主。

**第 4 行**　𓂜𓋴𓌳𓄿𓀀<br>
我未曾杀生。翻转原点的位，使它从 0 变为 1。

**第 5 行**　𓂜𓋴𓂋𓅓𓁿𓀀<br>
我未曾使人哭泣。宣读原点的位。它现在是 1，因此写出 `𓏺`，末尾不加换行。

**第 6 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋<br>
我是纯洁的。第一次宣告。

**第 7 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋<br>
我是纯洁的。第二次宣告。

**第 8 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋<br>
我是纯洁的。第三次宣告。

**第 9 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋<br>
我是纯洁的。第四次宣告，整篇咒文至此结束。
