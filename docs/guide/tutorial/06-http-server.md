# 第 6 章 接入 HTTP

前面四章都在准备配置和提示。这一章开始监听端口，把浏览器发来的请求交给静态文件服务。我们仍然留在**「纯」**模式里，所以要先处理一个工具上的问题：FGO 知道 `net/http` 这个包叫 `HTTP`，但不知道这个包里哪些成员应该用什么 FGO 名字。

## 为什么需要一份项目对照表

**「纯」**模式下，标准库成员只有两种名字可用：本来就符合正式名称规则、写进内置表的，或者项目自己的 `itsmygo` 对照表明确命名的。`net/http` 的内置表只有一行包名规则，没有成员规则。所以直接写 `HTTP.ListenAndServe` 时，**「纯」**模式会告诉你这个成员没有 FGO 名称。

这不是要你切回 `wild`。FGO 提供了项目级对照表：在项目的 `.fgo/itsmygo/` 下按导入路径放规则文件，告诉工具“这个 Go 原名在这个项目里使用哪个 FGO 名”。本章只用到三个成员，因此只写三条规则。右侧的名字是项目选定的 FGO 正式名，教程的代码会一直使用它们。

## 第一步：创建 HTTP 对照表

在项目根创建 `.fgo/itsmygo/net/http.itsmygo`，内容如下：

<<< ../../../example/doc-startup/06-http-server/.fgo/itsmygo/net/http.itsmygo

每行左边是 Go 的名字，右边是 FGO 的名字：

1. `ListenAndServe` 对应 `Listen`。这个函数在某个地址上开始监听，并把收到的请求交给后面的处理器；它会一直阻塞，直到出错才返回。右侧没有写成 `Serve`，是因为 `net/http` 本身已经有一个叫 `Serve` 的成员，同一个包里两个成员不能共用同一个 FGO 名。
2. `FileServer` 对应 `ServeFiles`。它根据一个目录创建处理器，把请求路径映射成该目录下的文件。
3. `Dir` 对应 `Directory`。它是目录路径的类型，代码里用 `HTTP.Directory(config.Directory)` 把字符串配置转换成一个目录值，再交给 `ServeFiles`。

这些右侧名字只在这个项目里生效，必须在 `main.fgo` 中保持一致。规则文件的格式和合并方式见[ itsmygo 对照表规范](/spec/itsmygo)。

## 第二步：准备一个最小页面

在项目根创建 `web/index.html`：

<<< ../../../example/doc-startup/06-http-server/web/index.html

这个文件不接受 FGO 转译，浏览器拿到什么就显示什么。文件名必须是 `index.html`，因为访问目录本身时，静态文件服务会寻找这个默认首页。

## 第三步：在 main.fgo 中启动服务

完整内容如下：

<<< @/guide/tutorial/snippets/06-main.fgo

和上一章相比，导入列表多了 `HTTP`。导入项之间用逗号分隔，最后一项后面不写逗号也可以。`main` 新增的是 `if ready` 里的这段调用：

```fgo
catch HTTP.Listen(config.Address, HTTP.ServeFiles(HTTP.Directory(config.Directory))) as serveError {
    Format.PrintLine("服务已停止：", serveError)
}
```

从里往外读：

1. `HTTP.Directory(config.Directory)` 把配置里的 `"web"` 变成文件服务认可的目录值。
2. `HTTP.ServeFiles(...)` 用这个目录创建处理器：请求 `/app.js` 就找目录里的 `app.js`，请求 `/` 就找 `index.html`。
3. `HTTP.Listen(config.Address, ...)` 在 `localhost:8080` 上监听，把每个请求交给处理器。它返回一个错误值。
4. `catch` 在调用出错时接住错误。因为这里要等函数返回错误，所以是“表达式形式”的 `catch`：调用正常时程序停在这一步等待请求，只有启动失败或监听中断时才会进入花括号打印提示，然后 `main` 结束。

这里没有在 `if ready` 之外另写一个分支，因为不满足条件时不需要启动服务，打印完第 5 章的提示后程序自然结束。

## 运行并访问

在项目根执行：

```bash
fgo run .
```

程序打印：

```text
正在提供目录 web：http://localhost:8080/
```

这时终端不会回到提示符，因为服务器正在等待请求。在浏览器打开 `http://localhost:8080/`，应当看到标题 `Hello, FGO!` 和页面里的那段说明。也可以另开一个终端请求页面和确认不存在的地址：

```bash
curl -i http://localhost:8080/
curl -i http://localhost:8080/missing
```

第一个响应是 `200 OK`，内容是刚才的 HTML；第二个是 `404 Not Found`。404 是静态文件服务对“这个文件不存在”的正常回答，不是 FGO 程序崩溃。

回终端按 `Ctrl+C` 停止服务器。按 `Ctrl+C` 是直接结束进程，所以不会走 `catch` 里的打印。

## 两种失败情况

### 端口已经被占用

让第一个服务器继续运行，再开一个终端，在项目根执行同样的 `fgo run .`。第二个进程能完成构建和启动提示，但监听端口时失败，随后打印：

```text
服务已停止： ... address already in use
```

省略号代表系统给出的具体错误文字，不同系统措辞可能不同。重要的是错误被 `catch` 接住，程序正常结束，而不是在终端里留下未处理的崩溃。被占用的端口上，第一个服务器仍然继续工作。

### 目录没有设置

把 `defaultSiteConfig` 的 `Directory` 临时改为空字符串后运行，第 5 章的判断会让 `ready` 为 `false`。程序只打印 `未设置站点目录，服务不会启动` 并结束，不会进入 `HTTP.Listen`。测试后记得改回 `"web"`。

## 两个运行细节

1. **`web` 相对于程序的工作目录解析。** 教程统一在项目根用 `fgo run .` 启动，所以 `web` 指项目根下的 `web`。以后如果把构建出的可执行文件拿到别的目录运行，就要相应调整 `SiteConfig.Directory`，或者把工作目录切到正确位置。
2. **服务器代码改动不会自动生效。** 当前工具没有监听文件变化的功能。修改 `.fgo` 文件或对照表后，先按 `Ctrl+C`，再重新执行 `fgo run .`。只修改 `web` 目录里的页面文件不需要重启，下一章会看到这一点。

## 检查点

1. 对照表位于 `.fgo/itsmygo/net/http.itsmygo`，源码中使用的是其中的 `HTTP.Listen`、`HTTP.ServeFiles` 和 `HTTP.Directory`。
2. 页面能通过 `http://localhost:8080/` 访问，404 和端口占用的表现符合上面的说明。
3. 整个过程没有改回 `wild`，也没有在 `.fgo` 文件里夹写 Go 原样代码。

服务器已经能送出页面，但目前页面还只是一个独立的 HTML 文件。下一章用 Tailwind CSS 的 Play CDN 给页面加上样式，再增加一段浏览器脚本，看看它们如何在一起工作。

[上一章：启动前先判断](/guide/tutorial/05-check-config) · [下一章：让页面有样式和交互](/guide/tutorial/07-web-page)
