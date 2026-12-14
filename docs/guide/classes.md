# 假 class 语法

FGO 提供一套 class 语法糖，生成 Go 的 struct、方法、构造函数和接口断言。

```fgo
type Greeter interface {
    Greet() string
}

class Go {
    Name: string

    function Greet() returns (string) {
        return "hello " + self.Name
    }
}

class Saber servantof Go realize Greeter {
    Rank: int

    function Greet() returns (string) {
        return commandspell.Greet() + "!"
    }
}
```

## 关键字

| FGO | Go 映射 |
|---|---|
| `class` | `type` + 方法 |
| `servantof` | 匿名字段嵌入 |
| `realize` | 编译期接口断言 |
| `commandspell` | 显式调用基类方法 |

## 生成结果

```fgo
type Greeter interface {
    Greet() string
}

type Go struct {
    Name string
}

func (self *Go) Greet() string {
    return "hello " + self.Name
}

func NewGo(Name string) *Go {
    return &Go{Name: Name}
}

type Saber struct {
    Go
    Rank int
}

func (self *Saber) Greet() string {
    return self.Go.Greet() + "!"
}

func NewSaber(Name string, Rank int) *Saber {
    return &Saber{Go: Go{Name: Name}, Rank: Rank}
}

var _ Greeter = (*Saber)(nil)
```

## 规则

::: warning
`go` 是 Go 关键字，不能作为类名；请写 `class Go`。
:::

- `class` 名称必须是标识符；`go` 是 Go 关键字，不能作为类名，使用 `Go`。
- `servantof` 只允许一个基类。
- `realize` 可以有多个接口：
  ```fgo
  class Saber servantof Go realize Hero, Spirit { ... }
  ```
- 方法默认生成指针 receiver，receiver 名统一为 `self`。
- 构造函数名为 `New<ClassName>`，参数是递归展开后的字段。
- 同文件内可以递归解析基类字段和 `commandspell` 方法路径。
- 跨文件/未知基类时，构造函数接收一个 `base Base` 参数，`commandspell` 只指向直接基类。
- `commandspell` 只允许 `commandspell.Method(...)`，不允许字段访问。
- 方法内部通过 `self` 访问当前对象。
- `class` 不支持泛型参数；需要泛型时使用 `type` 和普通函数。

## 重要限制：不是继承

::: warning
`servantof` 生成 Go embedding，不是虚继承。基类方法内部不会虚分派到子类，`commandspell` 只是显式调用基类方法。
:::

`servantof` 生成 Go embedding，不是虚继承：

- 基类方法会被提升到子类；
- 子类覆盖方法后，基类内部调用自己的方法不会虚分派到子类；
- 没有 vtable、构造函数链、析构函数、访问控制；
- `commandspell` 只是显式调用嵌入基类方法。

如果确实需要多态，使用方法接收 interface 的 Go 惯用法，而不是模拟 vtable。

## 构造字段冲突

如果基类和子类有同名字段，构造函数参数会冲突，生成时报错。需要显式重命名字段。
