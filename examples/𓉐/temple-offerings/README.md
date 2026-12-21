# Temple offerings

[中文逐行翻译](#圣书体逐行中译)

[𓊵.maat](𓊵.maat) finds the largest total you can collect from a row of altars if you must skip at least one altar between any two you take. It prints the maximum total as a decimal integer.

## Run

From this folder with Go 1.22 or later, pass the number of altars followed by one nonnegative integer per altar. Spaces and line breaks both separate fields.

In PowerShell, run

```powershell
'6 5 1 4 2 0 2' | go run ../../../cmd/maat ./𓊵.maat
```

In a POSIX shell, run

```sh
printf '6\n5 1 4 2 0 2\n' | go run ../../../cmd/maat ./𓊵.maat
```

The first `6` is the count. Taking altars 1, 3 and 6 gives `5 + 4 + 2`, so the program prints `11` followed by a newline. An input of `0` means there are no altars and produces `0`.

## How the program chooses

The program reads each offering once. It keeps two possible totals for the current altar.

| Choice | Register | How the total changes |
| --- | --- | --- |
| Skip | Ra 𓁚 | Keep the larger of the two previous totals. |
| Take | Thoth 𓁟 | Add the current offering to the previous skip total. |

Anubis 𓁢 computes the new take total before Ra changes. Ma'at 𓁦 counts the remaining altars. After the last altar the program prints the larger total. This dynamic programming approach uses four registers regardless of the number of altars.

[All examples](../../../.docs/examples.md) · [Register input and output](../../../.docs/language.md#named-registers)

## 圣书体逐行中译

译文按 [Ma'at 语言规范](../../../.docs/language.md)解读。神名代表寄存器，供品数代表寄存器里的整数。

### 隔坛取供

[𓊵.maat](𓊵.maat) 共 20 行。每轮结束时，拉持有跳过这一座的最佳总数，托特持有取这一座的最佳总数。两者最初都为 0。下文沿用上方的输入 `6 5 1 4 2 0 2`。

**第 1 行**　𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦<br>
抵达双重真理之殿时，应当诵读这些话。这是全篇的题名。

**第 2 行**　𓆓𓂧𓌃𓇋𓈖𓏌𓅱𓀀<br>
努诵念以下言辞。此行点明诵者。

**第 3 行**　𓇋𓈖𓆓𓁷𓎡𓊹𓉻𓎟𓐙𓂝𓏏𓏭𓁦𓁦<br>
向你致敬，伟大的神，双重真理之主。

**第 4 行**　𓇋𓅱𓀀𓂋𓐍𓎡𓅱𓇋𓂋𓈖𓎡<br>
我知晓你的名字。从这里起，以神名指代寄存器。

**第 5 行**　𓋴𓆓𓅓𓀀𓎛𓋴𓃀𓈖𓁦<br>
让玛阿特 𓁦 听取祭坛总数。示例输入的第一个数是 6，所以有六座祭坛待处理。

**第 6 行**　𓅱𓎛𓅓𓀀𓌃𓈖𓁦<br>
只要玛阿特所记的数仍大于 0，就再处理一座祭坛。若没有祭坛，直接转到第 15 行。

**第 7 行**　𓋴𓆓𓅓𓀀𓎛𓋴𓃀𓈖𓁢<br>
让阿努比斯 𓁢 读入当前祭坛的供品数，覆盖他手中的旧数。第一次读到 5。

**第 8 行**　𓂞𓈖𓀀𓈖𓁢𓊵𓈖𓁚<br>
给阿努比斯添上与拉 𓁚 等量的供品。要取当前祭坛，就只能接在上一座未取的方案之后。

**第 9 行**　𓇋𓂋𓅱𓂧𓈖𓄣𓈖𓁟𓂋𓄣𓈖𓁚<br>
若托特 𓁟 的心比拉的重，说明上一座取供品所得的总数更大。

**第 10 行**　𓈙𓃀𓈖𓀀𓊵𓈖𓁟𓎛𓈖𓂝𓊵𓈖𓁚<br>
交换拉和托特的供品，使较大的总数归拉。跳过当前祭坛时，上座取或不取都可以。

**第 11 行**　𓊵𓈖𓁟<br>
愿托特安息。合上第 9 行的判断。拉现在持有跳过当前祭坛所能得到的最大总数。

**第 12 行**　𓈙𓃀𓈖𓀀𓊵𓈖𓁟𓎛𓈖𓂝𓊵𓈖𓁢<br>
交换托特和阿努比斯的供品。托特接过第 8 行算出的总数，代表取当前祭坛的方案。

**第 13 行**　𓈖𓎛𓅓𓈖𓀀𓊵𓅓𓂝𓁦<br>
收回玛阿特的一份供品，待处理的祭坛数减一。

**第 14 行**　𓊵𓈖𓁦<br>
愿玛阿特安息。回到第 6 行，若仍有祭坛，就继续读下一座的供品数。

**第 15 行**　𓇋𓂋𓅱𓂧𓈖𓄣𓈖𓁟𓂋𓄣𓈖𓁚<br>
处理完所有祭坛后，若托特的心比拉的重，说明取最后一座的方案更好。

**第 16 行**　𓈙𓃀𓈖𓀀𓊵𓈖𓁟𓎛𓈖𓂝𓊵𓈖𓁚<br>
交换托特和拉的供品，把较大的总数交给拉。

**第 17 行**　𓊵𓈖𓁟<br>
愿托特安息。合上第 15 行的判断。无论是否发生交换，拉手中都是最终答案。

**第 18 行**　𓏞𓁟𓎛𓋴𓃀𓈖𓁚<br>
托特记下拉的供品数。用十进制输出最大总数并换行。示例取第 1、3、6 座，得到 `5 + 4 + 2 = 11`。

**第 19 行**　𓂜𓈖𓅓𓎛𓀀𓅓𓏏𓐍𓈖𓍝<br>
我未曾动过天平的铅垂线。这句誓言标志着具名寄存器部分结束。

**第 20 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽<br>
我是纯洁的。末尾的 𓊗𓏽 表示此言诵念四次，整篇咒文至此结束。
