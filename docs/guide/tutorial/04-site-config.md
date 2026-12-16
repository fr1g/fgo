# 第 4 章 描述站点配置

前两章让程序读取名字并生成问候。从这里开始，程序转为准备一台站点服务器，不再询问名字；问候改由后面的启动提示承担。启动服务器需要知道监听地址和站点目录，如果把这两个值直接写死在函数里，后面检查配置、打印提示和启动服务时就要到处重复它们。

## 本章目标

定义结构体 `SiteConfig`，把地址和目录放在一起，并由一个函数创建默认配置。程序改为打印配置：

```text
站点地址：localhost:8080
站点目录：web
```

## 把 main.fgo 改为下面这样

<<< @/guide/tutorial/snippets/04-main.fgo

这里新增了类型和构造函数：

1. `type SiteConfig struct { ... }` 定义一个有名字的结构体。`Address` 和 `Directory` 是两个字段，类型都是 `string`。字段写在类型后面，用冒号分隔。
2. `defaultSiteConfig` 返回 `SiteConfig`。函数体里用 `SiteConfig{ Address: ..., Directory: ... }` 创建值，两个字段都写了名字，顺序不影响结果。
3. 字段 `Address` 的值是 `"localhost:8080"`，即主机名和端口；`Directory` 的值是 `"web"`，表示项目根目录下的 `web` 目录。目录要到第 6 章才真正创建，现在它只是配置。
4. `main` 取得配置后，用 `config.Address` 和 `config.Directory` 读取字段，拼进提示文字再打印。

这里故意只用了 `let` 和 `+` 拼接。每行只做一件事，后面修改提示内容时更容易定位。

## 运行并检查

```bash
fgo run .
```

程序输出：

```text
站点地址：localhost:8080
站点目录：web
```

如果输出里多出一个空格，检查是不是把冒号后的文字拆成了 `Format.PrintLine` 的多个参数；`PrintLine` 会在参数之间插入空格。本章是先把“标签和值”拼成一个字符串再传进去。

## 检查点

1. 改地址或目录只需要改 `defaultSiteConfig` 里的一处。
2. `main` 不需要知道默认值具体是什么，只读取返回的 `config`。
3. 程序目前还不会打开网络端口，只是把配置打印出来。

配置可以写出来，也可能写错。下一章在启动任何东西之前，先判断目录是否已经设置。

[上一章：把问候交给函数](/guide/tutorial/03-functions) · [下一章：启动前先判断](/guide/tutorial/05-check-config)
