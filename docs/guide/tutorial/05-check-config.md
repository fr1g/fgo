# 第 5 章 启动前先判断

上一章把地址和目录收进了 `SiteConfig`。如果目录字段是空字符串，把它交给静态文件服务就等于没有说明要从哪里取文件。这一章先让程序判断配置是否可用，并把判断结果写进提示文字；下一章真正启动服务器时，同一个判断会决定要不要开始监听。

## 本章目标

增加两个函数：`canServe` 回答“配置能不能启动”，`startupMessage` 根据答案生成提示。程序仍然只打印文字，不打开端口。正常情况下输出：

```text
正在提供目录 web：http://localhost:8080/
```

## 把 main.fgo 改为下面这样

<<< @/guide/tutorial/snippets/05-main.fgo

新增的两个函数分别做两件事：

1. `canServe` 接收配置，返回一个 `bool`，表示是否可以启动。`if config.Directory == ""` 判断目录是不是空字符串；是就走 `if` 分支，否则走 `else`。两个分支都只给命名返回值 `ready` 赋值，最后用裸 `return` 返回它。
2. `startupMessage` 多接收一个 `ready` 参数。它在分支里拼出两种不同的提示：可以启动时给出目录和访问地址，不可以时明确说明服务不会启动。这样调用者只要打印返回的 `message`，不用再重复写两套提示。

`main` 的变化只有两步：先调用 `canServe(config)` 取得 `ready`，再把 `config` 和 `ready` 一起传给 `startupMessage`。没有被这两个函数用到的 `Address`、`Directory` 仍然来自同一个配置值，不需要全局变量。

## 运行并检查正常分支

```bash
fgo run .
```

输出：

```text
正在提供目录 web：http://localhost:8080/
```

## 走一遍空目录分支

打开 `main.fgo`，把 `defaultSiteConfig` 里的 `Directory: "web"` 临时改成 `Directory: ""`，保存后重新运行：

```text
未设置站点目录，服务不会启动
```

这说明判断确实在起作用。测试完把 `Directory` 改回 `"web"`，再运行一次确认恢复原输出。下一章的服务器启动条件就交给 `canServe`，空目录时程序只打印提示并结束。

## 检查点

1. 只有目录不是空字符串时，`canServe` 才返回 `true`。
2. 提示文字由 `startupMessage` 统一生成，`main` 不自己拼两种分支的文字。
3. 程序现在仍然不会访问网络，也没有要求 `web` 目录已经存在。

配置判断已经就位。下一章创建 `web` 目录，给 `net/http` 补上 FGO 名称，并真正把程序变成一个静态文件服务器。

[上一章：描述站点配置](/guide/tutorial/04-site-config) · [下一章：接入 HTTP](/guide/tutorial/06-http-server)
