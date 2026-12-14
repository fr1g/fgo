import { defineConfig } from 'vitepress'
import goLanguages from '@shikijs/langs/go'
import { createFgoGrammar } from '../../atlas/fgo-grammar.mjs'

const go = Array.isArray(goLanguages) ? goLanguages[0] : goLanguages
const fgo = createFgoGrammar(go)

export default defineConfig({
  lang: 'zh-CN',
  title: 'FGO',
  description: 'Formal Go 方言文档',
  cleanUrls: true,
  markdown: {
    languages: [go, fgo]
  },
  head: [
    ['meta', { name: 'theme-color', content: '#5b8def' }]
  ],
  themeConfig: {
    nav: [
      { text: '指南', link: '/guide/introduction' },
      { text: '与 Go 的差异', link: '/guide/differences' },
      { text: '规范', link: '/FGO' },
      { text: '示例', link: '/guide/examples' },
      { text: 'Playground', link: '/playground' }
    ],
    sidebar: {
      '/guide/': [
        {
          text: '开始',
          items: [
            { text: '介绍', link: '/guide/introduction' },
            { text: '设计原则', link: '/guide/principles' },
            { text: '与 Go 的差异', link: '/guide/differences' },
            { text: '快速开始', link: '/guide/getting-started' }
          ]
        },
        {
          text: '语法',
          items: [
            { text: '基础语法', link: '/guide/syntax' },
            { text: '类型系统', link: '/guide/types' },
            { text: '假 class', link: '/CLASSES' },
            { text: 'Playground', link: '/playground' },
            { text: '标准库映射', link: '/guide/stdlib' },
            { text: '导入与构建', link: '/guide/tooling' }
          ]
        },
        {
          text: '参考',
          items: [
            { text: '示例', link: '/guide/examples' },
      { text: 'Playground', link: '/playground' },
            { text: '当前限制', link: '/guide/limitations' }
          ]
        }
      ],
      '/': [
        {
          text: '规范',
          items: [
            { text: 'FGO 方言规范', link: '/FGO' },
            { text: '类型与变量声明', link: '/TYPES' },
            { text: 'itsmygo 对照表', link: '/ITSMYGO' },
            { text: '任务脚本', link: '/TASKS' }
          ]
        }
      ]
    },
    search: {
      provider: 'local'
    },
    outline: {
      level: [2, 3],
      label: '本页目录'
    },
    footer: {
      message: 'FGO: a more readable formal Go dialect',
      copyright: 'Built locally with VitePress'
    }
  }
})
