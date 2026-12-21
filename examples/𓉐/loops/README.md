# Scanning and clearing bits

[中文逐行翻译](#圣书体逐行中译)

Both programs start with two adjacent bits set to one. Each loop tests the bit under the head at the start of every iteration.

| File | How it traverses the tape | Output |
| --- | --- | --- |
| [𓍯.maat](𓍯.maat) | A single loop scans right and leaves the bits set. | `𓏺𓏺𓂜` |
| [𓃀𓏏.maat](𓃀𓏏.maat) | An inner loop clears each bit it prints. The outer loop checks a cleared cell on the way back. | `𓏺𓏺𓂜𓂜` |

## Run

Run each command separately from this folder with Go 1.22 or later. Neither program reads input or prints a trailing newline.

```sh
go run ../../../cmd/maat ./𓍯.maat
go run ../../../cmd/maat ./𓃀𓏏.maat
```

## Where does the extra zero come from?

In the single loop, the head starts at the origin, prints two ones and stops two cells to the right. Line 12 prints the zero that stopped the loop.

In the nested version, the inner loop starts one cell left of the origin. It prints and clears both ones, then stops one cell right of the origin. Line 13 prints the first zero. The head moves back to the cleared origin, so the outer loop exits. Lines 16–17 move left once more and print the second zero.

[All examples](../../../.docs/examples.md) · [Tape instructions](../../../.docs/language.md#body)

## 圣书体逐行中译

[单层循环（16 行）](#单层循环) · [嵌套循环（21 行）](#嵌套循环)

译文按 [Ma'at 语言规范](../../../.docs/language.md)解读。每份程序都从第 1 行重新编号。位带指令先译出祭文中的否认句，再说明读写头在这一行的动作。原点记作第 0 格，向右编号递增。

### 单层循环

[𓍯.maat](𓍯.maat) 共 16 行。读写头从原点向右扫描。每读到一个 1 就向右走一格，读过的位仍然保留。

**第 1 行**　𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦<br>
抵达双重真理之殿时，应当诵读这些话。这是全篇的题名。

**第 2 行**　𓆓𓂧𓌃𓇋𓈖𓏌𓅱𓀀<br>
努诵念以下言辞。此行点明诵者。

**第 3 行**　𓇋𓈖𓆓𓁷𓎡𓊹𓉻𓎟𓐙𓂝𓏏𓏭𓁦𓁦<br>
向你致敬，伟大的神，双重真理之主。

**第 4 行**　𓂜𓋴𓌳𓄿𓀀<br>
我未曾杀生。翻转原点，把第 0 格置为 1。

**第 5 行**　𓂜𓐍𓃀𓀀𓋴𓍿𓄿𓏏<br>
我未曾缩短量绳。向右移一格，到达第 1 格。

**第 6 行**　𓂜𓋴𓌳𓄿𓀀<br>
我未曾杀生。把第 1 格也从 0 翻为 1。现在有两个相邻的 1。

**第 7 行**　𓂜𓐍𓃀𓀀𓂧𓃀𓎛<br>
我未曾减少分量。向左移一格，回到原点，准备从第一个 1 开始读。

**第 8 行**　𓂜𓋴𓎛𓈎𓂋𓀀<br>
我未曾使人挨饿。检查脚下这一格。若为 1，就进入循环。若为 0，就越过第 11 行，直接执行第 12 行。

**第 9 行**　𓂜𓋴𓂋𓅓𓁿𓀀<br>
我未曾使人哭泣。把当前的 1 写成 `𓏺`。这一行会执行两次。

**第 10 行**　𓂜𓐍𓃀𓀀𓋴𓍿𓄿𓏏<br>
我未曾缩短量绳。向右移一格。第一轮到达第 1 格，第二轮到达第 2 格。

**第 11 行**　𓂜𓋴𓅓𓂋𓀀<br>
我未曾使人受苦。回到第 8 行，在新位置重新判断。第 2 格为 0，循环到此结束。

**第 12 行**　𓂜𓋴𓂋𓅓𓁿𓀀<br>
我未曾使人哭泣。读出使循环停止的 0，写出 `𓂜`。完整输出为 `𓏺𓏺𓂜`。

**第 13 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋<br>
我是纯洁的。第一次宣告。

**第 14 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋<br>
我是纯洁的。第二次宣告。

**第 15 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋<br>
我是纯洁的。第三次宣告。

**第 16 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋<br>
我是纯洁的。第四次宣告，整篇咒文至此结束。

### 嵌套循环

[𓃀𓏏.maat](𓃀𓏏.maat) 共 21 行。内层循环沿途清零。外层循环在返回时读到这些零，因而能停下来。

**第 1 行**　𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦<br>
抵达双重真理之殿时，应当诵读这些话。这是全篇的题名。

**第 2 行**　𓆓𓂧𓌃𓇋𓈖𓏌𓅱𓀀<br>
努诵念以下言辞。此行点明诵者。

**第 3 行**　𓇋𓈖𓆓𓁷𓎡𓊹𓉻𓎟𓐙𓂝𓏏𓏭𓁦𓁦<br>
向你致敬，伟大的神，双重真理之主。

**第 4 行**　𓂜𓋴𓌳𓄿𓀀<br>
我未曾杀生。把原点从 0 翻为 1。

**第 5 行**　𓂜𓐍𓃀𓀀𓂧𓃀𓎛<br>
我未曾减少分量。向左移一格，到达原点左侧的第 −1 格。

**第 6 行**　𓂜𓋴𓌳𓄿𓀀<br>
我未曾杀生。把第 −1 格也置为 1。读写头留在这两个 1 中较左的一格。

**第 7 行**　𓂜𓋴𓎛𓈎𓂋𓀀<br>
我未曾使人挨饿。进入外层循环。当前格若为 0，就跳过第 15 行，转到第 16 行。

**第 8 行**　𓂜𓋴𓎛𓈎𓂋𓀀<br>
我未曾使人挨饿。进入内层循环。只要脚下是 1，就读出它、清零并右移。遇到 0 时跳到第 13 行。

**第 9 行**　𓂜𓋴𓂋𓅓𓁿𓀀<br>
我未曾使人哭泣。将当前的 1 写成 `𓏺`。两轮依次读第 −1 格和第 0 格。

**第 10 行**　𓂜𓋴𓌳𓄿𓀀<br>
我未曾杀生。翻转刚刚读过的位，将它清为 0。

**第 11 行**　𓂜𓐍𓃀𓀀𓋴𓍿𓄿𓏏<br>
我未曾缩短量绳。向右移一格。第一轮到达原点，第二轮到达第 1 格。

**第 12 行**　𓂜𓋴𓅓𓂋𓀀<br>
我未曾使人受苦。回到第 8 行检查新位置。第 1 格本来就是 0，因此退出内层循环。

**第 13 行**　𓂜𓋴𓂋𓅓𓁿𓀀<br>
我未曾使人哭泣。读出第 1 格的 0，写出第一个 `𓂜`。

**第 14 行**　𓂜𓐍𓃀𓀀𓂧𓃀𓎛<br>
我未曾减少分量。向左移一格，回到已经清零的原点。

**第 15 行**　𓂜𓋴𓅓𓂋𓀀<br>
我未曾使人受苦。回到第 7 行检查外层循环。原点已是 0，外层循环不再重复。

**第 16 行**　𓂜𓐍𓃀𓀀𓂧𓃀𓎛<br>
我未曾减少分量。再向左移一格，回到最初开始扫描的第 −1 格。

**第 17 行**　𓂜𓋴𓂋𓅓𓁿𓀀<br>
我未曾使人哭泣。读出第 10 行曾清零的那一格，写出第二个 `𓂜`。完整输出为 `𓏺𓏺𓂜𓂜`。

**第 18 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋<br>
我是纯洁的。第一次宣告。

**第 19 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋<br>
我是纯洁的。第二次宣告。

**第 20 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋<br>
我是纯洁的。第三次宣告。

**第 21 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋<br>
我是纯洁的。第四次宣告，整篇咒文至此结束。
