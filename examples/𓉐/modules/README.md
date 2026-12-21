# Calling other Ma'at files

[𓂀𓏽.maat](𓂀𓏽.maat) reads a nonnegative integer, calls [𓏽.maat](𓏽.maat) and prints the result. The latter calls [𓏻.maat](𓏻.maat) twice. All three use the same integer register 𓁚. For input `6`, its value goes from 6 to 12 to 24.

## Run

From this folder, build the CLI once and run the entry file.

```sh
go build -o ../../../dist/ ../../../cmd/maat
../../../dist/maat --check ./𓂀𓏽.maat
echo 6 | ../../../dist/maat ./𓂀𓏽.maat
```

On Windows use `../../../dist/maat.exe`. The output is `24` followed by a newline. Keep all three files in one folder. The two helpers only update the register. Running either helper alone produces no output.

## 圣书体逐行中译

[文件调用](../../../.docs/language.md#calling-another-file)的写法是 `𓆓𓂧𓌃𓈖` 后面接文件名，省略扩展名。调用结束后，程序从下一行继续执行。下文以输入 `6` 为例。

### [𓂀𓏽.maat](𓂀𓏽.maat) · 主程序

**第 1 行**　𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦<br>
抵达双重真理之殿时，应当诵读这些话。

**第 2 行**　𓆓𓂧𓌃𓇋𓈖𓏌𓅱𓀀<br>
努诵念以下言辞。

**第 3 行**　𓇋𓈖𓆓𓁷𓎡𓊹𓉻𓎟𓐙𓂝𓏏𓏭𓁦𓁦<br>
向你致敬，伟大的神，双重真理之主。

**第 4 行**　𓇋𓅱𓀀𓂋𓐍𓎡𓅱𓇋𓂋𓈖𓎡<br>
我知晓你的名字。从这里起使用具名寄存器形式。

**第 5 行**　𓋴𓆓𓅓𓀀𓎛𓋴𓃀𓈖𓁚<br>
从标准输入读一个非负整数，存入拉 𓁚 的整数寄存器。这里输入 `6`。

**第 6 行**　𓆓𓂧𓌃𓈖𓏽<br>
调用同目录的 [𓏽.maat](𓏽.maat)。返回时，𓁚 已从 6 变为 24。

**第 7 行**　𓏞𓁟𓎛𓋴𓃀𓈖𓁚<br>
把 𓁚 的值写成十进制整数，随后换行。

**第 8 行**　𓂜𓈖𓅓𓎛𓀀𓅓𓏏𓐍𓈖𓍝<br>
我未曾动过天平的铅垂线。具名寄存器部分结束。

**第 9 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽<br>
我是纯洁的。此言诵念四次，主程序结束。

### [𓏽.maat](𓏽.maat) · 四倍

**第 1 行**　𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦<br>
抵达双重真理之殿时，应当诵读这些话。

**第 2 行**　𓆓𓂧𓌃𓇋𓈖𓏌𓅱𓀀<br>
努诵念以下言辞。

**第 3 行**　𓇋𓈖𓆓𓁷𓎡𓊹𓉻𓎟𓐙𓂝𓏏𓏭𓁦𓁦<br>
向你致敬，伟大的神，双重真理之主。

**第 4 行**　𓇋𓅱𓀀𓂋𓐍𓎡𓅱𓇋𓂋𓈖𓎡<br>
我知晓你的名字。从这里起使用具名寄存器形式。

**第 5 行**　𓆓𓂧𓌃𓈖𓏻<br>
第一次调用 [𓏻.maat](𓏻.maat)，将 𓁚 从 6 加倍为 12。

**第 6 行**　𓆓𓂧𓌃𓈖𓏻<br>
再次调用同一个文件，接着把 12 加倍为 24。

**第 7 行**　𓂜𓈖𓅓𓎛𓀀𓅓𓏏𓐍𓈖𓍝<br>
我未曾动过天平的铅垂线。具名寄存器部分结束。

**第 8 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽<br>
我是纯洁的。此言诵念四次。返回调用方，继续执行调用之后的那一行。

### [𓏻.maat](𓏻.maat) · 两倍

**第 1 行**　𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦<br>
抵达双重真理之殿时，应当诵读这些话。

**第 2 行**　𓆓𓂧𓌃𓇋𓈖𓏌𓅱𓀀<br>
努诵念以下言辞。

**第 3 行**　𓇋𓈖𓆓𓁷𓎡𓊹𓉻𓎟𓐙𓂝𓏏𓏭𓁦𓁦<br>
向你致敬，伟大的神，双重真理之主。

**第 4 行**　𓇋𓅱𓀀𓂋𓐍𓎡𓅱𓇋𓂋𓈖𓎡<br>
我知晓你的名字。从这里起使用具名寄存器形式。

**第 5 行**　𓂞𓈖𓀀𓈖𓁚𓊵𓈖𓁚<br>
把拉 𓁚 的供品加到自己名下，即把当前值加倍。两次调用使用同一个寄存器。

**第 6 行**　𓂜𓈖𓅓𓎛𓀀𓅓𓏏𓐍𓈖𓍝<br>
我未曾动过天平的铅垂线。具名寄存器部分结束。

**第 7 行**　𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽<br>
我是纯洁的。此言诵念四次。返回调用方，继续执行调用之后的那一行。
