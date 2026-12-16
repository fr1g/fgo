# 第 8 章 收束最终程序

站点已经具备页面、样式、交互和文件服务。上一章只改了 `web` 目录，这一章回到 `main.fgo`：启动时不仅打印站点根地址，还把两个本地文件的访问路径列出来，方便确认自己该打开什么。我们用字符串切片保存文件名，用循环逐项打印。

## 本章目标

在启动服务器之前打印：

```text
正在提供目录 web：http://localhost:8080/
http://localhost:8080/index.html
http://localhost:8080/app.js
```

随后服务器继续等待请求。`web` 目录里的两个文件和上一章完全相同，不需要改动。

## 把 main.fgo 改为下面这样

<<< @/guide/tutorial/snippets/08-main.fgo

新增的内容有两处。

### 用切片保存文件名

`siteFiles` 返回 `string/[]`，可以理解为“元素是字符串的列表”。函数体中的 `string/[]{"index.html", "app.js"}` 创建了一个包含两个字符串的切片，并把它赋给命名返回值 `files`，最后由裸 `return` 返回。

把文件名集中在这里，启动时列出的路径和第 7 章实际创建的文件就能一一对应。以后增加图片或其他文件时，只需要在这个列表里补一项，再创建对应文件。

### 用 for 循环打印访问路径

`printSiteFiles` 先取得列表，再执行：

```fgo
for (let index = 0; index < len(files); index++) {
    Format.PrintLine("http://" + config.Address + "/" + files[index])
}
```

1. 循环开始前，`let index = 0` 建立下标，从第一个元素开始。
2. 每轮开始先判断 `index < len(files)`。`len(files)` 是列表中元素的数量，这里是 2，所以有效的下标是 0、1。
3. 循环体用 `files[index]` 取出文件名，和 `http://`、配置里的地址拼成完整路径后打印。
4. 每轮结束时执行 `index++`，把下标加一，再回到条件判断。下标到达 2 时条件不再成立，循环结束。

`printSiteFiles` 没有返回值，因此函数签名里没有 `returns`。`main` 在确认 `ready` 为 `true` 后调用它，然后才进入上一章已经写好的 `HTTP.Listen`。目录为空时既不列路径也不监听端口，仍然按第 5 章的提示退出。

## 运行最终程序

确保当前在项目根，并且 `web` 目录包含两个文件，然后执行：

```bash
fgo run .
```

程序先打印启动信息和两条路径，然后停住等待请求。打开 `http://localhost:8080/`，确认上一章的 Tailwind 样式和按钮交互仍然正常；页面样式需要从 Tailwind Play CDN 加载，离线时文字和按钮仍在，但样式不会出现。按 `Ctrl+C` 停止程序。

## 最终项目结构

完成后的项目应当包含这些由你维护的文件：

```text
fgo-site/
├── .fgo/
│   ├── fgoflags
│   └── itsmygo/
│       └── net/
│           └── http.itsmygo
├── web/
│   ├── index.html
│   └── app.js
├── fgo.json
├── go.mod
└── main.fgo
```

`.gengo` 是运行命令生成的中间目录，不在上面的清单里。

## 最终验收

逐项做一遍下面的检查：

1. `.fgo/fgoflags` 仍然写着 `"mode": "pure"` 和 `"language": "chs"`；`fgo run .` 没有模式错误或转译错误，除构建信息外还能看到程序输出。
2. 浏览器打开 `http://localhost:8080/` 能看到带样式的页面，点击按钮后次数增加。
3. 直接访问 `http://localhost:8080/app.js` 得到 `200`，访问 `http://localhost:8080/style.css` 或不存在的路径得到 `404`。
4. 把配置中的目录临时清空后运行，程序只打印未设置目录的提示并结束；改回 `"web"` 后恢复。
5. 服务器运行期间再启动一次，第二个进程打印服务已停止的原因后退出，第一个进程不受影响。
6. 停止服务器并修改 `main.fgo` 或对照表，重新运行后改动生效；只修改 `web` 下的文件则刷新浏览器即可。

## 接下来可以做什么

这个服务器只有静态文件和一个固定端口，足够用来练习，但不是一份完整的生产部署方案。它没有登录、上传、数据库或 HTTPS，也不会自动重启。以此为起点，你可以尝试：

1. 把 `Address` 改成别的端口，观察启动提示和访问地址一起变化。
2. 把 `Directory` 指向另一个子目录，放入不同的页面，确认浏览器只能访问该目录下的文件。
3. 阅读[标准库映射](/guide/stdlib)和[ itsmygo 对照表规范](/spec/itsmygo)，给新的标准库 API 添加自己的 FGO 名称。
4. 继续阅读[基础语法](/guide/syntax)与[类型系统](/guide/types)，把配置和文件列表改写成更适合自己的结构。

从打印一条问候开始，到现在能把 HTML、JavaScript 和从 Tailwind Play CDN 加载的样式送进浏览器，你使用的一直是同一种模式、同一份不断长大的程序。先把每一步运行起来，再让下一步多解决一个问题，这就是这组教程想留下的节奏。

[上一章：让页面有样式和交互](/guide/tutorial/07-web-page) · [回到教程导览](/guide/tutorial/)
