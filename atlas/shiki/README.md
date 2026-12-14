# Shiki 原型

## 运行

先安装文档站依赖：

```bash
cd docs
npm install
cd ..
```

运行可工作的派生 grammar 原型：

```bash
node atlas/shiki/merge-test.mjs
```

运行 `source.go` include 的失败试验：

```bash
node atlas/shiki/test.mjs
```

## 结论

- `test.mjs`：通过 `include: source.go` 扩展，FGO 关键字不稳定，放弃。
- `merge-test.mjs`：克隆 Go grammar，修改 `name`/`scopeName`，前置 FGO 关键字，并用 `begin/end` 把 `@\`...\`@` 原样块嵌入 `source.go`。块外 FGO 关键字、块内 Go 关键字都能正确着色。
  - 需要同时加载 Go grammar，`include: source.go` 才能解析。

推荐把 `merge-test.mjs` 的逻辑变成构建期 grammar 生成器，或者直接在 VitePress 配置里构造 `fgo` grammar 对象。
