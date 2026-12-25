import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitepress'
import goLanguages from '@shikijs/langs/go'
import { createFgoGrammar } from '../../atlas/fgo-grammar.mjs'

const go = Array.isArray(goLanguages) ? goLanguages[0] : goLanguages
const fgo = createFgoGrammar(go)
const itsmygo = {
  name: 'itsmygo',
  displayName: 'itsmygo',
  scopeName: 'source.itsmygo',
  patterns: [
    { match: '//.*$', name: 'comment.line.double-slash.itsmygo' },
    { match: '\\+=|=', name: 'keyword.operator.assignment.itsmygo' },
  ],
}

const repositoryURL = 'https://github.com/fr1g/fgo'
const repositoryRoot = fileURLToPath(new URL('../..', import.meta.url))

function gitOutput(args) {
  try {
    return execFileSync('git', args, {
      cwd: repositoryRoot,
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    }).trim()
  } catch {
    return ''
  }
}

function getBuildMetadata() {
  let fullCommit = gitOutput(['rev-parse', 'HEAD'])
  let shortCommit = fullCommit ? gitOutput(['rev-parse', '--short=7', 'HEAD']) : ''
  let commitDate = fullCommit ? gitOutput(['show', '-s', '--format=%cs', 'HEAD']) : ''
  const environmentCommit = (process.env.GITHUB_SHA || '').trim()
  if (!fullCommit && environmentCommit) {
    fullCommit = environmentCommit
    shortCommit = environmentCommit.slice(0, 7)
  }
  if (!commitDate && fullCommit) {
    commitDate = gitOutput(['show', '-s', '--format=%cs', fullCommit])
  }
  return { fullCommit, shortCommit, commitDate }
}

const buildMetadata = getBuildMetadata()
const footerParts = [
  `<a href="${repositoryURL}/blob/main/LICENSE" target="_blank" rel="noreferrer">LICENSE</a>`,
]
if (buildMetadata.commitDate) {
  footerParts.push(`Updated ${buildMetadata.commitDate}`)
}
if (buildMetadata.shortCommit) {
  const commitURL = `${repositoryURL}/commit/${buildMetadata.fullCommit}`
  footerParts.push(`Built from <a href="${commitURL}" target="_blank" rel="noreferrer">${buildMetadata.shortCommit}</a>`)
}

const footer = {
  message: 'FGO: Formal GO Language, licensed under modified WTFPL',
  copyright: footerParts.join(' · '),
}

const zhThemeConfig = {
  nav: [
    { text: '指南', link: '/guide/introduction', activeMatch: '^/guide/(?!examples)' },
    { text: '规范', link: '/spec/', activeMatch: '^/spec/' },
    { text: '示例', link: '/guide/examples' },
    { text: 'Playground', link: '/playground' }
  ],
  sidebar: [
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
      text: '语言',
      items: [
        { text: '基础语法', link: '/guide/syntax' },
        { text: '类型系统', link: '/guide/types' },
        { text: '假 class 语法', link: '/guide/classes' },
        { text: '标准库映射', link: '/guide/stdlib' },
        { text: '导入与构建', link: '/guide/tooling' }
      ]
    },
    {
      text: '实践',
      items: [
        {
          text: '逐步教程',
          items: [
            { text: '教程导览', link: '/guide/tutorial/' },
            { text: '1. 第一个程序', link: '/guide/tutorial/01-hello-world' },
            { text: '2. 读取标准输入', link: '/guide/tutorial/02-standard-input' },
            { text: '3. 把问候交给函数', link: '/guide/tutorial/03-functions' },
            { text: '4. 描述站点配置', link: '/guide/tutorial/04-site-config' },
            { text: '5. 启动前先判断', link: '/guide/tutorial/05-check-config' },
            { text: '6. 接入 HTTP', link: '/guide/tutorial/06-http-server' },
            { text: '7. 让页面有样式和交互', link: '/guide/tutorial/07-web-page' },
            { text: '8. 阶段性成果：HTTP服务器', link: '/guide/tutorial/08-final-server' },
            { text: '9. 错误处理', link: '/guide/tutorial/09-errors' },
            { text: '10. panic 处理', link: '/guide/tutorial/10-panic' },
            { text: '11. class 与 type', link: '/guide/tutorial/11-class-type' },
            { text: '12. async、dispatch、callback', link: '/guide/tutorial/12-async' },
            { text: '13. 处理流', link: '/guide/tutorial/13-streams' },
            { text: '14. 阶段性成果：网络应用聊天室', link: '/guide/tutorial/14-chat-room' },
            { text: '15. Web 应用：REST 与 WebSocket', link: '/guide/tutorial/15-web-chat' },
            { text: '结语：然后呢？', link: '/guide/tutorial/final' }
          ]
        },
        { text: '示例', link: '/guide/examples' },
        { text: 'Playground', link: '/playground' },
        { text: '当前限制', link: '/guide/limitations' }
      ]
    },
    {
      text: '规范参考',
      items: [
        { text: 'FGO 方言规范', link: '/spec/' },
        { text: '类型与变量声明', link: '/spec/types' },
        { text: 'itsmygo 对照表', link: '/spec/itsmygo' },
        { text: '任务脚本', link: '/spec/tasks' }
      ]
    }
  ],
  search: { provider: 'local' },
  outline: { level: [2, 3], label: '本页目录' },
  footer,
}

const enThemeConfig = {
  nav: [
    { text: 'Guide', link: '/en/guide/introduction', activeMatch: '^/en/guide/(?!examples)' },
    { text: 'Specification', link: '/en/spec/', activeMatch: '^/en/spec/' },
    { text: 'Examples', link: '/en/guide/examples' },
    { text: 'Playground', link: '/en/playground' }
  ],
  sidebar: [
    {
      text: 'Getting Started',
      items: [
        { text: 'Introduction', link: '/en/guide/introduction' },
        { text: 'Design Principles', link: '/en/guide/principles' },
        { text: 'Differences from Go', link: '/en/guide/differences' },
        { text: 'Getting Started', link: '/en/guide/getting-started' }
      ]
    },
    {
      text: 'Language',
      items: [
        { text: 'Basic Syntax', link: '/en/guide/syntax' },
        { text: 'Type System', link: '/en/guide/types' },
        { text: 'Pseudo-class Syntax', link: '/en/guide/classes' },
        { text: 'Standard Library Mapping', link: '/en/guide/stdlib' },
        { text: 'Imports and Building', link: '/en/guide/tooling' }
      ]
    },
    {
      text: 'Practice',
      items: [
        {
          text: 'Step-by-step Tutorial',
          items: [
            { text: 'Tutorial Guide', link: '/en/guide/tutorial/' },
            { text: '1. First Program', link: '/en/guide/tutorial/01-hello-world' },
            { text: '2. Reading Standard Input', link: '/en/guide/tutorial/02-standard-input' },
            { text: '3. Passing the Greeting to a Function', link: '/en/guide/tutorial/03-functions' },
            { text: '4. Describing Site Configuration', link: '/en/guide/tutorial/04-site-config' },
            { text: '5. Checking Before Starting', link: '/en/guide/tutorial/05-check-config' },
            { text: '6. Connecting to HTTP', link: '/en/guide/tutorial/06-http-server' },
            { text: '7. Styling and Interactivity', link: '/en/guide/tutorial/07-web-page' },
            { text: '8. Milestone: HTTP Server', link: '/en/guide/tutorial/08-final-server' },
            { text: '9. Error Handling', link: '/en/guide/tutorial/09-errors' },
            { text: '10. Panic Handling', link: '/en/guide/tutorial/10-panic' },
            { text: '11. class and type', link: '/en/guide/tutorial/11-class-type' },
            { text: '12. async, dispatch, callback', link: '/en/guide/tutorial/12-async' },
            { text: '13. Handling Streams', link: '/en/guide/tutorial/13-streams' },
            { text: '14. Milestone: Network Chat Application', link: '/en/guide/tutorial/14-chat-room' },
            { text: '15. Web App: REST and WebSocket', link: '/en/guide/tutorial/15-web-chat' },
            { text: 'Afterword: What Now?', link: '/en/guide/tutorial/final' }
          ]
        },
        { text: 'Examples', link: '/en/guide/examples' },
        { text: 'Playground', link: '/en/playground' },
        { text: 'Current Limitations', link: '/en/guide/limitations' }
      ]
    },
    {
      text: 'Specification Reference',
      items: [
        { text: 'FGO Dialect Specification', link: '/en/spec/' },
        { text: 'Types and Variable Declarations', link: '/en/spec/types' },
        { text: 'itsmygo Mapping Tables', link: '/en/spec/itsmygo' },
        { text: 'Task Scripts', link: '/en/spec/tasks' }
      ]
    }
  ],
  search: { provider: 'local' },
  outline: { level: [2, 3], label: 'On this page' },
  footer,
}

export default defineConfig({
  lang: 'zh-CN',
  title: 'FGO',
  description: 'Formal Go 方言文档',
  cleanUrls: true,
  markdown: {
    languages: [go, fgo, itsmygo]
  },
  head: [
    ['meta', { name: 'theme-color', content: '#009966' }]
  ],
  locales: {
    root: {
      label: '简体中文',
      lang: 'zh-CN'
    },
    en: {
      label: 'English',
      lang: 'en-US',
      link: '/en/',
      description: 'Formal Go dialect documentation',
      themeConfig: enThemeConfig
    }
  },
  themeConfig: zhThemeConfig
})
