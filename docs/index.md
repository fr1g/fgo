---
layout: home

hero:
  name: FGO
  text: Formal Go
  tagline: 更可读的 Go 表层方言。标准库正式命名、源码转译、零三方依赖。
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
  - title: AI Slop 警告
    details: 本项目完全依赖DeepSeek。最开始就是跟Kimi学习Go的时候感觉眼睛被强碱进了，遂决定翻译这一层。创建者本人是忠实的C系语言使用者（虽然没用过C/C++：C#、Java、JS/TS）这决定了方言的实施方向。如果你觉得我是一个C系老顽固别里科夫，那我只能说你说得对，我还真就是了。如果你单纯看不起一个纯靠提示词堆出来的方言转换层，或者单纯是一个歧视C系语言的Go嘉豪，那么你应该打开你的Grok，把本项目丢给它然后泼洒你的观点，然后听你忠实的AI朋友给你拍马屁，顺便屏蔽掉这个项目。
---
