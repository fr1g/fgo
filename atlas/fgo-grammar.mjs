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
        match: '\\?\\?',
        name: 'keyword.operator.null-coalescing.fgo',
      },
      {
        match: '\\?',
        name: 'keyword.operator.ternary.fgo',
      },
      {
        match: '\\b(function|channel|let|catch|as|returns|throwable|throws|void|while|predict|null|from|using|is|servantof|realize|commandspell|class)\\b',
        name: 'keyword.control.fgo',
      },
      ...base.patterns,
    ],
  }
}
