# FGO 假 class 设计讨论

> 这是讨论稿，不是已实现语法。

目标：在 Go 里提供类似 class 的写法：

```fgo
class Go {
    Name: string

    function Greet() returns (string) {
        return "hello"
    }
}

class Saber servantof Go realize Servant {
    function Greet() returns (string) {
        return commandspell.Greet() + "!"
    }
}
```

对应关系：

- `realize` = implements（接口实现检查）
- `servantof` = extends（Go embedding）
- `commandspell` = super（显式调用基类方法）

## 推荐映射

```go
type Go struct {
    Name string
}

func (g *Go) Greet() string {
    return "hello"
}

type Saber struct {
    Go
}

func (s *Saber) Greet() string {
    return s.Go.Greet() + "!"
}

var _ Servant = (*Saber)(nil)
```

- `class` -> `type`
- `servantof` -> 匿名字段嵌入
- `realize` -> `var _ Interface = (*Class)(nil)` 编译期检查
- `commandspell` -> 显式访问嵌入字段并调用方法

## 关键语义

### servantof 不是真正的继承

Go embedding 是组合 + 方法提升：

- `Saber` 会提升 `Go` 的方法；
- `Saber` 覆盖同名方法后，`Go` 自己内部调用 `Greet` 仍然调用 `Go.Greet`，不会虚分派到 `Saber.Greet`；
- 没有 `super` 的动态链；
- `commandspell.Greet()` 只是 `s.Go.Greet()` 的语法糖。

这与 Java/C# 的 class 继承不同，必须在文档中明确。

### realize

```fgo
class Saber servantof Go realize Servant, Spirit {
}
```

生成：

```go
var _ Servant = (*Saber)(nil)
var _ Spirit = (*Saber)(nil)
```

它只做编译期断言，不会自动生成方法。

### commandspell

在方法内：

```fgo
commandspell.Greet()
```

生成：

```go
s.Go.Greet()
```

限制：

- 只支持调用基类方法，不支持基类字段初始化等复杂语义；
- 如果基类名/方法名冲突，需要显式规则；
- 基类方法内部不会虚分派到子类；
- 多层 `servantof` 需要决定只查直接基类还是递归提升。

## 需要决定的问题

1. `class go` 到底指什么？
   - 如果类名是 `go`：Go 关键字，不能直接生成 `type go`。
   - 如果类名是 `Go`：可以生成 `type Go`，`go` 关键字不冲突。
   - 如果是“class 化的 Go”，建议统一用 `Go`。
2. `servantof` 只允许单继承，还是允许多个嵌入？
   - 单继承更接近 class 语义；
   - 多嵌入会带来字段/方法歧义和 `commandspell` 指向谁的问题。
3. 方法 receiver 默认用指针还是值？
   - 推荐指针，便于 `realize` 断言 `(*Saber)(nil)`。
4. 是否生成构造函数？
   - 例如 `NewSaber` / `Saber.new`；
   - Go 没有构造函数，需要显式决定字段初始化。
5. 字段可见性/静态成员/类方法是否支持？
6. `commandspell` 是否只允许在方法体内，且只调用直接基类？
7. 接口方法中是否允许默认实现？Go 接口不允许，FGO 需要拆成嵌入结构体或 helper。

## 建议的第一版

- `class` 只生成 struct + 方法；
- `servantof` 只允许一个基类，生成匿名字段；
- `realize` 生成编译期断言；
- `commandspell` 只支持 `commandspell.Method(...)`，生成 `receiver.Base.Method(...)`；
- 方法默认指针 receiver；
- 不自动生成构造函数；
- 不承诺虚分派，文档明确这是“Go 风格的假 class”；
- 如果确实需要多态，使用方法接收 interface 的 Go 惯用法，不模拟 vtable。
