# predict / panic 示例

演示 `predict` 生成的延迟块在 `panic` 时执行，并用 `recover` 读取 panic 值。

```bash
cd examples/predict
go tool fgo run .
```

预期输出：

```text
main: before panic
predict recovered: predict example panic
```

程序会正常退出，因为 `predict` 中的 `recover()` 阻止了 panic 继续向上传播。

如果把 `recover()` 去掉，`predict` 仍然会执行，但 panic 会继续传播并打印 Go 的 panic 栈。
