# Primes

[中文逐行翻译](#圣书体逐行中译)

[𓈗.maat](𓈗.maat) reads a limit and writes every prime up to it.

A river is as wide as the number under test. A walker crosses it in equal strides, first of two breaths, then of three, and so on. A stride that ends exactly on the far bank divides the number. If the first stride to do so is as long as the river itself, the number is prime.

## Run

From this folder with Go 1.22 or later, run

```sh
echo 30 | go run ../../../cmd/maat ./𓈗.maat
```

The output has one numeral per line: 𓏻 𓏼 𓏾 𓐀 𓎆𓏺 𓎆𓏼 𓎆𓐀 𓎆𓐂 𓎇𓏼 𓎇𓐂, or 2 3 5 7 11 13 17 19 23 29.

## How the poem works

| Silence of | Length |
| --- | --- |
| mooring 𓊾, far bank 𓈇 | The number, the width of the river |
| near bank 𓈅, far bank 𓈇 | One less |
| heel 𓃀, toe 𓂾 | One less than the stride |
| dawn 𓇼, moon 𓇹 | The limit |

| What is heard in one breath | What it means | What follows |
| --- | --- | --- |
| Mooring without a footfall | The stride misses the bank | The bow 𓌒 stretches the stride by one |
| Mooring with a footfall | The stride divides the number | The next river is one wider |
| Mooring with the first footfall | Nothing shorter divided it | Thoth writes the number |

Before each new river the far bank races the horizon 𓈌, which lies as far away as the limit. If the horizon comes first, the far bank is never spoken and the poem falls silent.

[All examples](../../../.docs/examples.md) · [Ways of saying things](../../../.docs/language.md#ways-of-saying-things)

## 圣书体逐行中译

译文按 [Ma'at 语言规范](../../../.docs/language.md)解读。圆圈里的是名字，两个名字之间的沉默就是数。

**第 1 行**　𓄂𓏏𓂝𓅓𓍹𓊾𓍺𓍹𓈅𓍺𓍹𓈇𓍺𓍹𓇼𓍺<br>
开篇：系舟，近岸，远岸，黎明。这是宽为 1 的河。

**第 3 行**　𓏇𓇋𓎼𓂋𓀁𓄔𓅓𓈖𓀀<br>
如我听见的沉默，

**第 4 行**　𓎼𓂋𓀁𓈖𓍹𓇼𓍺𓍹𓇹𓍺𓎛𓈖𓂝𓍹𓊾𓍺𓎛𓈖𓂝𓍹𓂻𓍺<br>
便是黎明与月之间的沉默；月升时，舟已系岸，足已落地。读入上限，并宣告宽为 1 的河已经走完。

**第 6 行**　𓏇𓇋𓎼𓂋𓀁𓈖𓍹𓇼𓍺𓍹𓇹𓍺<br>
如黎明与月之间的沉默，

**第 7 行**　𓎼𓂋𓀁𓈖𓍹𓊾𓍺𓎛𓈖𓂝𓍹𓂻𓍺𓂜𓈖𓍹𓈇𓍺𓍹𓈌𓍺<br>
便是系舟、落足同息之后，到天际的沉默；若远岸先到，天际便不出声。

**第 9 行**　𓏇𓇋𓎼𓂋𓀁𓈖𓍹𓊾𓍺𓍹𓈇𓍺<br>
如系舟与远岸之间的沉默，

**第 10 行**　𓎼𓂋𓀁𓈖𓍹𓈅𓍺𓂜𓈖𓍹𓈌𓍺𓍹𓈇𓍺𓎛𓈖𓂝𓍹𓈗𓍺<br>
便是近岸与远岸之间的沉默，其间不见天际；河随远岸一同出现。新的河宽了 1。若天际先到，说明已达上限，全诗就此沉默。

**第 12 行**　𓏇𓇋𓎼𓂋𓀁𓈖𓍹𓈅𓍺𓍹𓈇𓍺<br>
如近岸与远岸之间的沉默，

**第 13 行**　𓎼𓂋𓀁𓈖𓍹𓈝𓍺𓍹𓊾𓍺<br>
便是启行与系舟之间的沉默。走完整条河，恰好系舟。

**第 15 行**　𓏇𓇋𓎼𓂋𓀁𓈖𓍹𓃀𓍺𓍹𓂾𓍺<br>
如足跟与足尖之间的沉默，

**第 16 行**　𓎼𓂋𓀁𓈖𓍹𓈝𓍺𓍹𓂻𓍺𓎛𓈖𓂝𓍹𓁶𓍺<br>
便是启行与落足之间的沉默；这是第一步。

**第 17 行**　𓎼𓂋𓀁𓈖𓍹𓂻𓍺𓂜𓈖𓍹𓊾𓍺𓍹𓂻𓍺<br>
便是落足与落足之间的沉默，直到系舟。

**第 18 行**　𓎼𓂋𓀁𓈖𓍹𓊾𓍺𓂜𓈖𓍹𓂻𓍺𓍹𓌒𓍺<br>
便是系舟与张弓之间的沉默，只在系舟而无落足之时。步子没有踩到岸边，准备把它拉长。

**第 20 行**　𓏇𓇋𓎼𓂋𓀁𓈖𓄤<br>
如圆满的沉默，

**第 21 行**　𓎼𓂋𓀁𓈖𓍹𓈗𓍺𓍹𓃀𓍺<br>
河之后便是足跟。

**第 22 行**　𓎼𓂋𓀁𓈖𓍹𓊾𓍺𓂜𓈖𓍹𓂻𓍺𓍹𓃀𓍺<br>
系舟而无落足，之后便是足跟。

**第 23 行**　𓎼𓂋𓀁𓈖𓍹𓊾𓍺𓎛𓈖𓂝𓍹𓂻𓍺𓍹𓈅𓍺<br>
系舟与落足同息，之后便是近岸。步长整除河宽，换下一条河。

**第 24 行**　𓎼𓂋𓀁𓈖𓍹𓊾𓍺𓎛𓈖𓂝𓍹𓁶𓍺𓏞𓁟𓎼𓂋𓀁𓈖𓍹𓊾𓍺𓍹𓈇𓍺<br>
系舟与第一步同息，托特记下系舟与远岸之间的沉默。没有更短的步子能整除它，这是质数。

**第 26 行**　𓏇𓇋𓎼𓂋𓀁𓈖𓏺<br>
如一息的沉默，

**第 27 行**　𓎼𓂋𓀁𓈖𓍹𓌒𓍺𓍹𓂾𓍺𓎛𓈖𓂝𓍹𓈝𓍺<br>
张弓之后，便是足尖与启行。步子比先前长 1。

**第 29 行**　𓏇𓇋𓎼𓂋𓀁𓈖𓏻<br>
如两息的沉默，

**第 30 行**　𓎼𓂋𓀁𓈖𓍹𓈗𓍺𓍹𓂾𓍺𓎛𓈖𓂝𓍹𓈝𓍺<br>
河之后，便是足尖与启行。每条新河都从步长 2 走起。

**第 32 行**　𓇋𓅱𓆑𓊪𓅱<br>
至此而终。
