# 第 3 章 把问候交给函数

上一章已经能从标准输入读到名字，并直接拼出问候。这一章把“根据名字生成问候”拆成独立函数，`main` 只负责取得名字、调用函数和打印结果。服务器启动时也要打印一句由配置决定的话，先把“生成一句话”这件事独立出来，后面就能继续往里加信息。

## 本章目标

定义一个接收名字、返回问候文字的 `greeting` 函数，并在 `main` 中调用它。运行时的交互和上一章一样：

```text
请输入你的名字：Ada
Hello, Ada!
```

## 把 main.fgo 改为下面这样

<<< @/guide/tutorial/snippets/03-main.fgo

读取输入的部分和上一章相同，新增的是 `greeting`：

```fgo
function greeting(name: string) returns (message: string) {
    message = "Hello, " + name + "!"
    return
}
```

逐项说明：

1. 参数写成 `name: string`，表示这个函数需要一个字符串，进入函数后可以用 `name` 读取它。
2. `returns (message: string)` 声明函数返回一个字符串，并在函数体内给这个返回值起名 `message`。这种写法叫命名返回值。
3. 函数把问候写进 `message`。`+` 在这里拼接字符串。
4. 最后的 `return` 没有写返回值，因为它返回的就是已经赋好值的 `message`。函数执行到这里就结束。

`main` 里先用上一章的方式取得名字 `name`，再调用 `greeting(name)`，把返回值存进变量 `message`，最后打印。注意，`main` 里的 `message` 和函数签名里的 `message` 是两个不同作用域里的名字；后者只在 `greeting` 函数体内有效，不会和调用者的变量混在一起。

## 运行并检查

在项目根目录运行：

```bash
fgo run .
```

输入 `Ada` 后，输出和上一章一样：

```text
请输入你的名字：Ada
Hello, Ada!
```

可以试着输入不同的名字，确认每次问候都随之变化。函数本身不用改，因为名字已经通过参数传给它了。

## 检查点

1. 打印语句仍然留在 `main` 中，`greeting` 只负责生成文字。
2. 不调用 `greeting` 时，`main` 不会凭空得到那句问候。
3. 修改输入的名字，输出跟着变化，而 `greeting` 的代码不需要改动。

现在问候已经能由函数生成。下一章开始准备服务器，程序不再询问名字，而是增加两块配置：它在哪个地址等待浏览器，以及从哪个目录提供文件。

[上一章：从标准输入读取名字](/guide/tutorial/02-standard-input) · [下一章：描述站点配置](/guide/tutorial/04-site-config)
