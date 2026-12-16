# 第 2 章 从标准输入读取名字

上一章的问候是写死的。要让程序先问一句“你是谁”，再把名字放进问候里，就需要从标准输入读取一行文字。FGO 提供了一个类似 JavaScript `prompt()` 的内置助手 `Format.ReadLine`，不必自己准备读取器和缓冲区。

## 本章目标

运行时先显示提示，读取你输入的一行名字，再打印带名字的问候。在终端执行 `fgo run .` 后，一次完整的交互如下，其中 `Ada` 是你键入的内容：

```text
请输入你的名字：Ada
Hello, Ada!
```

## 把 main.fgo 改为下面这样

<<< @/guide/tutorial/snippets/02-main.fgo

绿色行是这一章新增的，红色行是从上一章删掉的。红色行只帮助你看清改动，不属于新文件；代码块右上角的复制按钮会跳过它们。

关键代码是这三句：

```fgo
let name = Format.ReadLine("请输入你的名字：")
catch name as inputError {
    Format.PrintLine("读取输入失败：", inputError)
    return
}
```

1. `Format.ReadLine` 是 FGO 提供的输入助手，不是 `fmt` 的成员。可以传一个提示字符串，也可以不传。传入时它先把提示写到标准输出，不自动换行，所以你可以在同一行继续键入名字。
2. 每调用一次读取一行，行尾的换行符会被去掉，返回的字符串就是 `name`。这也是为什么后面拼接时不用再处理回车或换行。
3. 读取可能失败，例如输入在还没有读到任何内容时就结束了。因此它返回的是“文字加错误”两个结果。`let name = ...` 先接住文字，紧跟着的 `catch name as inputError` 检查同一次读取的错误，只有出错时才进入花括号，此时错误值叫 `inputError`。
4. 出错时程序打印原因，然后执行 `return` 结束 `main`，不会继续打印问候。`catch` 的错误变量只在花括号内有效，离开代码块就用不到了。

在成功读取的分支里，`name` 就是一个普通字符串。`Format.PrintLine("Hello, " + name + "!")` 把固定的开头、名字和感叹号拼在一起打印。

## 运行并检查

在项目根目录执行：

```bash
fgo run .
```

看到提示后键入名字并回车：

```text
请输入你的名字：Ada
Hello, Ada!
```

再试一次，直接回车提交空行。读取本身是成功的，`name` 是空字符串，所以会打印 `Hello, !`。本章没有校验姓名是否为空；读取空行和读取失败是两回事。

还可以测试读取失败：在提示出现后，macOS 或 Linux 终端按 `Ctrl+D`，Windows 终端按 `Ctrl+Z` 再回车，让标准输入结束。程序会打印读取错误并结束，例如：

```text
请输入你的名字：读取输入失败： EOF
```

其中 `EOF` 表示输入已经结束，具体文字由系统给出。程序没有把这种情况当成正常的名字来处理。

## 检查点

1. 提示没有换行，名字可以在提示后面直接键入。
2. 正常输入时打印的是带名字的问候，不再是固定名字。
3. 输入结束时先打印错误原因，并且不会再打印 `Hello, ...`。
4. 所有读取都通过 `Format.ReadLine` 完成，没有引入原生导入或自己创建读取器。

## Go正常来说会怎么做（扩展）

`Format.ReadLine` 是 FGO 为方便读取一行而提供的助手。如果你以后打算完全迁移到 Go，会发现 Go 标准库更常见的做法是先准备一个变量，再让 `fmt.Scan` 把读到的内容写进这个变量。下面是一段完整的 Go 程序，不属于 `fgo-site` 项目，可以单独保存为 `main.go`：

<<< ../../../example/doc-startup/02-standard-input-scan-go/main.go

在保存它的目录执行 `go run main.go`，输入 `Ada` 后得到：

```text
读取了 1 项： Ada
```

这段 Go 代码依次做了四件事：

1. `var name string` 先准备一个字符串变量。还没有读到内容时，它的值是空字符串 `""`。
2. `fmt.Scan(&name)` 读取标准输入，并把结果写入 `name`。这里的 `&name` 取的是 `name` 的内存地址，不是名字的文字内容。
3. `Scan` 返回两个值：读到并成功赋值的项数 `n`，以及可能的错误 `err`。成功读到一个名字时，`n` 是 1。
4. `if err != nil` 处理读取失败，`return` 之后不会继续打印。成功时再用 `fmt.Println` 打印结果。

为什么要把地址交给 `Scan`？调用函数时，普通参数传进去的是一份值。如果只传 `name` 当前的内容，`Scan` 拿到的是副本，改它不会影响外面的 `name`。传地址相当于告诉 `Scan`：“结果请写到那个变量所在的位置。”因此必须先有 `var name string`，再把这个已有变量的地址传进去，`Scan` 才能反向把新值赋给它。

`Scan` 和上一节的 `ReadLine` 还有一个区别：`Scan` 按空白分隔读取一项，空格、制表符和换行都算分隔。输入 `Ada Lovelace` 时，它只会把 `Ada` 写入 `name`，剩下的内容留在输入里。`ReadLine` 则一直读到行尾，把整行作为一个字符串返回。

### FGO 里的 `out` 替代了 `&name`

Go 在每次调用时都要显式写 `&name`。FGO 把这个取地址的动作收在参数位置上，写成 `out name`：

```fgo
var name: string
let count = Format.Scan(out name)
catch count as scanErr {
    Format.PrintLine("读取输入失败：", scanErr)
    return
}
```

`out name` 表示“把这个已有变量的地址传进去”，函数通过地址直接写回原来的 `name`。它不会复制 `name` 的内容，也不是声明新变量。这里的 `var name: string` 和 `let count = Format.Scan(out name)` 对应 Go 的 `var name string` 和 `fmt.Scan(&name)`；`count` 接住返回的项数，紧跟着的 `catch count as scanErr` 接住同一次调用的错误，写法和上一节的 `ReadLine` 一致。编译后传参等价于 `&name`。FGO 的 `out` 只能出现在函数调用的参数位置，具体规则见[基础语法的 out 地址传参](/guide/syntax#out-地址传参)。

`Scan` 的原名本身已经是合法的 FGO formal 名称，内置表也显式把它登记为正式名，因此 **「纯」** 模式可以直接写 `Format.Scan`，不需要为它另建项目对照表。把 `main.fgo` 改成下面这个扩展版本就能运行。绿色是相对主线程序增加的行，红色是删掉的行；复制按钮会跳过红色行：

<<< @/guide/tutorial/snippets/02-scan-main.fgo

和上一节的 Go 程序一样，输入 `Ada` 后运行 `fgo run .`，会打印：

```text
读取了 1 项： Ada
```

这段代码仍然在 **「纯」** 模式下运行，也没有使用原生导入。它把“先准备变量、再把地址交给 Scan”的过程直接摆了出来，而 `ReadLine` 则把提示、读取和错误一起收进了助手。这个扩展是可选的：继续下一章前恢复主线中的 `main.fgo` 即可，后面的配置章节和服务器章节都不依赖这个分支。

现在 `main` 同时负责读取名字、生成问候和打印。下一章把“生成问候”拆成独立函数，让 `main` 只负责取得名字并打印结果。
