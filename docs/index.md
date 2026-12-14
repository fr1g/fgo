---
layout: home

hero:
  name: FGO
  text: Formal Go
  tagline: 更可读的 Go 表层方言。标准库正式命名、来源转译、零三方依赖。
  actions:
    - theme: brand
      text: 开始阅读
      link: /guide/introduction
    - theme: alt
      text: 与 Go 的差异
      link: /guide/differences
    - theme: alt
      text: 快速开始
      link: /guide/getting-started

features:
  - title: 正式命名
    details: fmt 写作 Format，strings 写作 String，strconv 写作 Text；通过 itsmygo 对照表统一标准库名称。
  - title: 可读的声明
    details: let、catch、returns/throws、类型后置数组/切片、type-first/colon 声明、解构和 null。
  - title: 保持 Go
    details: 生成普通 Go 代码，继续使用 Go 工具链、go.mod、测试、cgo 和现有 .go 文件。
  - title: 可安装
    details: 通过 go install 或 go tool + tool 指令在项目中运行，无需把工具二进制放进仓库。
---
