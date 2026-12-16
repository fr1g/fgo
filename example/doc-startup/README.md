# doc-startup 示例项目

这里保存[实践教程](../../docs/guide/tutorial/index.md)每一章对应的独立 FGO 项目，用于对照教程运行和查看完整代码。第 1 到第 8 章分别在下列目录中：

| 目录 | 对应章节 | 运行结果 |
|---|---|---|
| `01-hello-world/` | 第 1 章 第一个程序 | 打印 `Hello, FGO!` |
| `02-standard-input/` | 第 2 章 从标准输入读取名字 | 读取一行名字并打印问候 |
| `03-functions/` | 第 3 章 把问候交给函数 | 用函数生成问候 |
| `04-site-config/` | 第 4 章 描述站点配置 | 打印 `SiteConfig` |
| `05-check-config/` | 第 5 章 启动前先判断 | 检查站点目录配置 |
| `06-http-server/` | 第 6 章 接入 HTTP | 在本地提供静态文件服务 |
| `07-web-page/` | 第 7 章 让页面有样式和交互 | 用 Tailwind Play CDN 和 JavaScript 展示页面 |
| `08-final-server/` | 第 8 章 收束最终程序 | 启动时列出路径并提供完整站点 |

另外保留教程中出现的两个第 2 章对照项目：

- `02-standard-input-scan/`：FGO 中用 `var`、`Format.Scan` 和 `out` 读取输入的扩展版本。
- `02-standard-input-scan-go/`：同一操作在 Go 中的写法，使用 `fmt.Scan(&name)`；这个目录是普通 Go 程序，不是 FGO 项目。

## 运行方式

每个 FGO 项目都使用纯模式，并在 `go.mod` 中声明了本仓库作为 `go tool fgo` 的本地工具。在仓库根执行：

```bash
cd example/doc-startup/01-hello-world
go tool fgo run .
```

也可以使用全局安装的 `fgo`：

```bash
cd example/doc-startup/01-hello-world
fgo run .
```

第 2 章需要标准输入；第 6 到第 8 章会启动 `http://localhost:8080/`，按 `Ctrl+C` 停止。第 7、8 章的样式来自 Tailwind CSS Play CDN，预览样式时需要能访问 jsDelivr；离线时页面文字和按钮仍然存在，但不会加载 Tailwind 样式。

Go 对照程序用普通 Go 工具链运行：

```bash
cd example/doc-startup/02-standard-input-scan-go
go run .
```

各章项目相互独立，`.gengo/` 是运行后生成的中间目录，不应提交。项目中的 `.fgo/itsmygo/` 示例只在对应的章节项目中生效。

完整讲解见[实践教程](../../docs/guide/tutorial/index.md)。
