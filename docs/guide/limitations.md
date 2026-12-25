# 当前限制

FGO 仍在收敛中。下面区分语法限制、构建限制，以及已经完成的能力。

## 用户模式限制

- 项目模式与界面语言配置在 `fgo.json`（JSON），并可继承可选的全局 `~/.fgo/fgo.json`；缺失时默认 `wild` 和 `chs`；非法 JSON、未知模式、非法 `userLanguage` 值或 `mode`/`level` 冲突会使转译失败。`userLanguage` 可选 `chs`（默认）或 `en`，当前影响生成的 apidoc 界面和提示文字。
- `pure` 模式只允许 FGO 形式导入（`import { Package }`，支持 `Package as Alias` 且项间必须用逗号分隔）和 `function`/`channel` 长关键字，拒绝 Go 原生导入、原生导入别名、`func`/`chan`、Go 原版包名/成员名；包装包只导出有明确 itsmygo 命名规则的符号（未重命名的 Go 原版符号不会生成）。Go 原样块只警告不拒绝。
- `pure` 模式下 class 方法只接受 `this` 指代当前对象，`self` 在普通方法和模板字符串中都被禁用；`wild`/`learner` 两者都可用，`learner` 会对 `self` 发出警告。
- 因此，`pure` 项目要用内置表未覆盖成员的标准库 API（例如 `net/http` 的 `ListenAndServe`、`FileServer`），需要在项目 `.fgo/itsmygo/` 下为这些成员补规则，包装才会暴露对应的 FGO 名称；不要为了使用它们切回 `wild`。做法见[实践教程第 6 章](/guide/tutorial/06-http-server)。
- `learner` 模式只增加翻译期警告，不改变生成结果；警告覆盖 FGO 兜底/语法糖与 Go 实际写法之间的注意点，不会阻止构建。

## 语法限制

- 旧 `[]T` / `[N]T` 在类型位置会报错；普通表达式位置的 `[]T{...}` 仍可能直接透传（见下方“语义提醒”）。
- 真实数组/切片变量解构（例如 `let [a, b] = values`）、嵌套解构、对象解构尚未支持。
- 解构的 rest 和默认值只支持右侧是顶层元组列表；`const` 解构不支持 rest，rest 不能和共享类型同时使用。
- `let` / `var` 的带类型解构（如 `let [a: int, b] = f()`）会先声明有类型的名字再绑定；`var` 在未给全部名字显式类型时会生成短变量声明 `a, b := f()`。需要真正的 `var` 语义时请写显式类型或元组列表。
- 括号名字组只支持无初始化器；初始化请用 `[a, b]: T = [...]`。
- `var` / `const` 类型注解以及参数、结果、结构体字段中的 `func`、`struct`、`interface` 类型表达式尚未接入；`type F func(...)` 和 `returns func() int` 例外。
- type-first 自定义类型依赖当前文件已知类型名；跨文件类型、class 名、泛型参数、点导入类型建议用 `name: Type`。
- 不同显式类型的多返回值 `var` 声明尚未支持。
- 复杂嵌套泛型需要圆括号，例如 `Box<(Box<int>)>`；无括号 `>>` 会报错。
- 接口方法参数/结果遵循函数规则，但接口方法签名不支持 `returns` / `throws`，需要写原生 Go 结果类型。
- `is` 只支持简单名字、限定名、指针和后缀数组/切片；map、func、chan、struct 和泛型类型断言报错。
- class 不支持泛型参数；`servantof` 只允许一个基类。
- `from` 是保留前缀，不能作为变量名、字段名或选择器。
- `new`、`oftype`、`typeof` 是上下文关键字：`new` 只在 `new Type(...)` / `new Type{...}` 中识别，`oftype` / `typeof` 只在 `switch` 头部识别；其他位置仍可作为普通标识符。
- `while` 是上下文关键字；结构体字段和接口方法不要用 `while` 命名，它们当前会被当作循环关键字重写。
- 同一参数/结果列表内混用 type-first 和 colon 不会报错，但结果列表可能被 Go 重新解释为命名结果；建议一个列表只用一种风格。

## 构建与 wrapper 限制

- 只对带有 itsmygo 表的包生成 wrapper；没有表的包保持原生 import。
- 内置表只覆盖常见标准库；项目 `.fgo/itsmygo/` 表可以覆盖内置规则，也可以为能被 `go list` 解析的自定义包新增表。
- 包级变量 wrapper 是快照：改写 `OS.Output`、`OS.Input`、`OS.ErrorOutput` 这类 wrapper 变量不会反向影响原标准库变量。
- 泛型函数会生成转发函数；泛型类型别名暂不支持，会跳过并给出警告。
- 影子构建使用 `GOWORK=off`，`go.work` 不参与。
- 嵌套模块会被跳过并给出警告；名称大小写不敏感的 `fgo_std` 是根目录保留名。
- `fgo clean` 只删除带 `.fgo_shadow` 标记的 `.gengo`；手工创建的 `.gengo` 不会被删除。
- 原样块内容由用户保证是合法 Go。

## 已经完成

- 长写关键字、let、catch
- returns / throws / 命名 error
- null
- while、括号化控制头
- is / using / predict
- 接口方法参数/结果、泛型参数、多行 returns
- var/const 类型顺序
- 解构声明（顶层元组，含 rest/默认值）
- 结构体字段
- 函数参数/结果逐项类型
- 泛型定义 `<...>` 和 `from Foo<T>`
- `type Name from Type` 新类型定义
- 嵌套泛型括号
- 混合 import 列表与原生 `@"path"` / `"path"`
- 语句级 `??`（仅独立单行的 `let` / 简单赋值）
- 带显式类型的语句级三元表达式（独立单行 `var` 声明初始化器，或已声明变量/`obj.field` 简单选择器赋值）
- 假 class，以及 `new Type(...)` / `new Type{...}` 类构造语法和 `___Constructor<ClassName>`
- 类型 switch 头部 `switch oftype` / `switch typeof`（含括号写法）
- 构建前缺失外部依赖检查与交互安装
- 分组 `var` / `const`、多行单条声明
- 数组长度常量与 `from Foo<T>`
- 项目自定义 itsmygo 表（标准库或自定义包）

## 语义提醒

- `is` 是布尔检查，不绑定断言值。
- 命名 error 不会自动透传内部调用错误。
- `throws` 使用命名 error 时，函数体末尾缺失的 `return` 会在转译期自动补裸 `return`；已有末尾 `return` 不重复补，未命名 error 不自动补。
- 所有多返回值透传统一必须写 `return from <表达式>`，普通 `return` 只承担普通返回值或显式 error 返回。
- `using` 两变量时第二个变量是条件；一变量时生成 `!= nil`。
- `catch` 支持一个或多个变量的 `let` 或重新赋值后紧跟的绑定形式，也支持直接写 `catch <表达式> as <错误名> { ... }`，只要表达式返回列表的最后一项是 `error`（普通返回值会丢弃为 `_`）；结果列表推断覆盖本文件函数、类型方法以及已导入包（包括无 itsmygo 表的第三方包）的函数和命名类型方法。
- `??` 只支持 `let name = a ?? b` 和简单赋值 `name = a ?? b`，要求左侧为可空类型，不能用在 `var`/`const` 声明、函数参数、`return` 或嵌套表达式中；`const` 即使带显式类型也不支持。
- 三元表达式只支持独立单行的单变量/简单选择器赋值：带显式类型的 `var` 声明（`var string a = cond ? b : c` / `var a: string = cond ? b : c`），或对已声明变量的赋值（`a = cond ? b : c`），或 `obj.field = cond ? b : c`（通过 `___temp_variable_pick_teritary_序号` 临时变量）；只计算命中的分支，不支持 `const`、索引/调用接收者左值和嵌套三元。
- `const`（即使带显式类型）不能使用 `??` 或三元表达式：Go 常量不可为可空类型且不可在 `if/else` 中赋值，`??`/三元在 FGO 中又是语句级降级；需要这些行为时请改用 `var`/`let` 变量。
- 表达式位置的 `[]T{...}` / `[N]T{...}` 目前仍可能直接透传；新代码请使用 `T[]` / `T[N]`。
- 模板字符串支持简单变量或要求所有引用变量都已声明的简单表达式；复杂表达式（如 `${err.Error()}`）会使用 `___temp_string_insert_placement_序号` 临时变量。空 `${}`、未声明变量、带空格的 `${ name }`、纯字面量（如 `${1}`）和表达式内函数字面量会原样保留；表达式内不运行 FGO 方言预处理。
- 静默失败只适用于可确认返回 `(T, error)` 的单变量赋值/`let` 声明；不会修正第一返回值与目标变量的类型不匹配，也不处理表达式语句或多变量赋值。
