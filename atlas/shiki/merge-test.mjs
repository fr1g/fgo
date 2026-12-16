import { createHighlighter } from '../../docs/node_modules/shiki/dist/index.mjs'
import goLanguage from '../../docs/node_modules/@shikijs/langs/dist/go.mjs'

const go = Array.isArray(goLanguage) ? goLanguage[0] : goLanguage
const fgoKeywords = {
  match: '\\b(function|channel|let|catch|as|returns|throwable|throws|void|while|predict|null|from|using|is|out|class|servantof|realize|commandspell|self|this|async|dispatch|callback|alike)\\b',
  name: 'keyword.control.fgo',
}
const fgoTemplate = {
  begin: '\\$`',
  beginCaptures: { 0: { name: 'punctuation.definition.string.begin.fgo' } },
  end: '`',
  endCaptures: { 0: { name: 'punctuation.definition.string.end.fgo' } },
  name: 'string.quoted.raw.template.fgo',
  patterns: [
    {
      match: '\\$\\{[^}]*\\}',
      name: 'variable.other.interpolation.fgo',
    },
  ],
}
const fgoOperators = [
  {
    match: '\\?\\?',
    name: 'keyword.operator.null-coalescing.fgo',
  },
  {
    match: '\\?',
    name: 'keyword.operator.ternary.fgo',
  },
]

// FGO grammar is derived from Go, but raw blocks embed the original Go grammar.
const fgo = {
  ...go,
  name: 'fgo',
  displayName: 'FGO',
  scopeName: 'source.fgo',
  patterns: [
    {
      begin: '@`',
      end: '`@',
      name: 'meta.embedded.block.go.fgo',
      patterns: [{ include: 'source.go' }],
    },
    fgoTemplate,
    ...fgoOperators,
    fgoKeywords,
    ...go.patterns,
  ],
}

// Go must also be loaded so `include: source.go` inside raw blocks resolves.
const highlighter = await createHighlighter({ themes: ['github-dark'], langs: [go, fgo] })

const code = `function main() {
    let value = null
    @\`
    func raw() {
        value := 1
        _ = value
        _ = nil
    }
    \`@
    if value is int/[] {
        Format.PrintLine("ok")
    }
}
`

const html = highlighter.codeToHtml(code, { lang: 'fgo', theme: 'github-dark' })
console.log(html)
