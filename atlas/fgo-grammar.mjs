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
        match: '\\b(function|channel|let|catch|as|returns|throwable|throws|void|while|predict|null|from|using|is|out|servantof|realize|base|class|self|this|async|dispatch|callback|alike|new|oftype|typeof)\\b',
        name: 'keyword.control.fgo',
      },
      ...(function () {
        const typePatterns = [
          { match: '\\b(channel|from|function)\\b', name: 'keyword.control.fgo' },
          { include: '#type-declarations-without-brackets' },
          { match: '[A-Za-z_][\\w\\.]*(?:<[^>\\n]*>)?(?:\\[[^\\]\\n]*\\])*', name: 'entity.name.type.go' },
        ]
        return [
          {
            match: '\\b(var|const)\\s+(\\(?\\s*[A-Za-z_]\\w*(?:\\s*,\\s*[A-Za-z_]\\w*)*\\s*\\)?)\\s*:\\s*([^=\\n]+?)(?=\\s*(?:=|$))',
            captures: {
              1: { patterns: [{ include: '#keywords' }] },
              2: { patterns: [{ include: '#delimiters' }, { match: '[A-Za-z_]\\w*', name: 'variable.other.assignment.go' }] },
              3: { patterns: typePatterns },
            },
          },
          {
            match: '\\b(var|const)\\s+((?:\\*|\\[\\])?(?:channel\\s+)?[A-Za-z_][\\w\\.]*(?:<[^>\\n]*>)?(?:\\[[^\\]\\n]*\\])*)\\s+([A-Za-z_]\\w*)',
            captures: {
              1: { patterns: [{ include: '#keywords' }] },
              2: { patterns: typePatterns },
              3: { name: 'variable.other.assignment.go' },
            },
          },
        ]
      })(),
      ...base.patterns,
    ],
  }
}
