// Derived FGO grammar. Pass the Shiki Go grammar as input; do not mutate it.
export function createFgoGrammar(go) {
  const base = Array.isArray(go) ? go[0] : go
  return {
    ...base,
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
      {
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
      },
      {
        match: '\\?\\?',
        name: 'keyword.operator.null-coalescing.fgo',
      },
      {
        match: '\\?',
        name: 'keyword.operator.ternary.fgo',
      },
      {
        match: '\\b(function|channel|let|catch|as|returns|throwable|throws|void|while|predict|null|from|using|is|out|servantof|realize|commandspell|class)\\b',
        name: 'keyword.control.fgo',
      },
      ...base.patterns,
    ],
  }
}
