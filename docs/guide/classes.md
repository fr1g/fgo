# 假 class 语法

FGO 提供一套 class 语法糖，生成 Go 的 struct、方法、构造函数和接口断言。下面按写法逐个对照 FGO 源码与生成结果。示例默认运行在 **「纯」** 模式下，因此 receiver 名是 `this`；`wild` / `learner` 下生成 `self`。

## 关键字

| FGO | Go 映射 |
|---|---|
| `class` | `type` + 方法 |
| `new Type(...)` | 调用生成的构造器 `___ConstructorType(...)` |
| `new Type{...}` | 用字段字面量直接初始化对象，生成 `&Type{...}` |
| `servantof` | 匿名字段嵌入 |
| `realize` | 编译期接口断言 |
| `base` | 显式调用基类方法 |
| `this` | 当前对象；`wild`/`learner` 也接受 `self` |

## class：字段、方法和构造器

```fgo
class Go {
    Name: string

    function Greet() returns (string) {
        return "hello " + this.Name
    }
}
```

生成：

```go
type Go struct {
    Name string
}

func (this *Go) Greet() string {
    return "hello " + this.Name
}

func ___ConstructorGo(Name string) *Go {
    return &Go{Name: Name}
}
```

- `class` 生成 struct、方法、构造函数和接口断言。
- 构造函数名为 `___Constructor<ClassName>`，返回 `*<ClassName>`，参数是递归展开后的字段。

## 实例化：new Type(...) 与 new Type{...}

```fgo
let hero = new Go("gopher")
let partial = new Go{Name: "gopher"}
```

生成：

```go
hero := ___ConstructorGo("gopher")
partial := &Go{Name: "gopher"}
```

- `new <ClassName>(...)` 调用生成的构造器，生成 `___Constructor<ClassName>(...)`；不再生成 `New<ClassName>` 名字。
- `new <TypeName>{Field: value, ...}` 不调用构造器函数，而是生成 `&TypeName{Field: value, ...}` 指针复合字面量；未写的字段使用零值，适合只初始化部分字段。
- 两种 `new` 写法都只在 `new` 后紧跟类型名并出现 `(` 或 `{` 时识别；Go 内建的 `new(T)`（`new` 后直接跟括号）保持原样。

## servantof：嵌入基类字段

```fgo
class Saber servantof Go {
    Rank: int
}
```

生成：

```go
type Saber struct {
    Go
    Rank int
}

func ___ConstructorSaber(Name string, Rank int) *Saber {
    return &Saber{Go: Go{Name: Name}, Rank: Rank}
}
```

- `servantof` 生成 Go 匿名字段嵌入；示例中 `Saber` 嵌入了 `Go`。
- 构造函数会递归展开基类字段；同一文件内可以递归解析基类字段和 `base` 方法路径。
- 跨文件/未知基类时，构造函数接收一个 `base Base` 参数，`base` 只指向直接基类。

## base：调用基类方法

```fgo
class Saber servantof Go {
    Rank: int

    function Greet() returns (string) {
        return base.Greet() + "!"
    }
}
```

生成：

```go
type Saber struct {
    Go
    Rank int
}

func (this *Saber) Greet() string {
    return this.Go.Greet() + "!"
}

func ___ConstructorSaber(Name string, Rank int) *Saber {
    return &Saber{Go: Go{Name: Name}, Rank: Rank}
}
```

- `base` 只允许 `base.Method(...)`，不允许字段访问。

## realize：编译期接口断言

```fgo
type Greeter interface {
    Greet() string
}

class Saber servantof Go realize Greeter {
    Rank: int
}
```

生成：

```go
type Greeter interface {
    Greet() string
}

type Saber struct {
    Go
    Rank int
}

func ___ConstructorSaber(Name string, Rank int) *Saber {
    return &Saber{Go: Go{Name: Name}, Rank: Rank}
}

var _ Greeter = (*Saber)(nil)
```

- `realize` 生成 `var _ 接口 = (*类名)(nil)` 编译期断言；接口没有实现时 Go 编译器会报错。
- 也可以实现多个接口：

  ```fgo
  class Saber servantof Go realize Hero, Spirit { ... }
  ```

## this 与 self

```fgo
class Greeter {
    Name: string

    function Greet() returns (string) {
        return "hello " + this.Name
    }
}
```

- 方法默认生成指针 receiver。
- **「纯」** 模式生成名为 `this` 的 receiver：`func (this *Greeter) Greet()`。
- `wild` / `learner` 生成名为 `self` 的 receiver，并把源码里的 `this` 归一化为 `self`：`func (self *Greeter) Greet()`。
- 方法内部用 `this` 访问当前对象；`wild` 和 `learner` 也接受 `self`。`learner` 使用 `self` 时会警告，`pure` 只在当前对象位置接受 `this`，写 `self` 会报错。模板字符串插值中的写法也遵循同一规则。
- `class` 不支持泛型参数；需要泛型时使用 `type` 和普通函数。

## 重要限制：不是继承

::: warning
`servantof` 生成 Go embedding，不是虚继承。基类方法内部不会虚分派到子类，`base` 只是显式调用基类方法。
:::

`servantof` 生成 Go embedding，不是虚继承：

- 基类方法会被提升到子类；
- 子类覆盖方法后，基类内部调用自己的方法不会虚分派到子类；
- 没有 vtable、构造函数链、析构函数、访问控制；
- `base` 只是显式调用嵌入基类方法。

如果确实需要多态，使用方法接收 interface 的 Go 惯用法，而不是模拟 vtable。

## 构造字段冲突

如果基类和子类有同名字段，构造函数参数会冲突，生成时报错。需要显式重命名字段。

::: warning
`go` 是 Go 关键字，不能作为类名；请写 `class Go`。
:::

- `class` 名称必须是标识符；`go` 是 Go 关键字，不能作为类名，使用 `Go`。
- `servantof` 只允许一个基类。
