// Lightweight FGO completion for CodeMirror 6. No type checking.

export const fgoKeywords = [
  'class', 'servantof', 'realize', 'base', 'new', 'self', 'this', 'async', 'dispatch', 'callback', 'alike',
  'oftype', 'typeof',
  'function', 'channel', 'let', 'catch', 'as',
  'returns', 'throws', 'throwable', 'void',
  'while', 'predict', 'null', 'from', 'using', 'is', 'out',
  'var', 'const', 'type', 'struct', 'interface',
  'map', 'chan', 'func', 'select', 'switch', 'case',
  'default', 'defer', 'go', 'range', 'return', 'break',
  'continue', 'fallthrough', 'if', 'else', 'for',
  'import', 'package', 'goto',
]

// Keep this in sync with internal/itsmygo/builtin/*.itsmygo.
export const fgoOperators = ['??']

export const fgoPackages = [
  'Format', 'String', 'Text', 'OS', 'IO', 'Errors', 'Sort', 'Time',
  'Math', 'Bytes', 'BufferIO', 'Path', 'FilePath', 'HTTP', 'URL',
  'JSON', 'Log', 'Flag', 'Context', 'Sync', 'Unicode', 'UTF8',
  'Random', 'SecureRandom', 'Process',
]

/**
 * Collect a best-effort set of local names from FGO source.
 * This is intentionally lexical: it handles common declarations, not all scopes.
 */
export function collectFgoNames(text) {
  const names = new Set()
  const add = (name) => {
    if (name && name !== '_' && /^[A-Za-z_]\w*$/.test(name)) names.add(name)
  }

  const declaration = /\b(?:let|var|const)\s+([A-Za-z_]\w*)/g
  let match
  while ((match = declaration.exec(text))) add(match[1])

  const typedDeclaration = /\b(?:let|var|const)\s+(?:[A-Za-z_][\w./[\]]*\s+)?([A-Za-z_]\w*)\s*:/g
  while ((match = typedDeclaration.exec(text))) add(match[1])

  const destructuring = /\b(?:let|var|const)\s*\[([^\]]+)\]/g
  while ((match = destructuring.exec(text))) {
    for (const part of match[1].split(',')) {
      const name = part.trim().replace(/^\.\.\./, '').split(/[=:]/)[0].trim()
      add(name)
    }
  }

  const params = /\b(?:function|func)\s+(?:[A-Za-z_]\w*)?\s*\(([^)]*)\)/g
  while ((match = params.exec(text))) {
    for (const part of match[1].split(',')) {
      const name = part.trim().split(/[=:]/)[0].trim()
      add(name)
    }
  }

  const classFields = /\bclass\s+[A-Za-z_]\w*[^{]*\{([\s\S]*?)\}/g
  while ((match = classFields.exec(text))) {
    const field = /^\s*([A-Za-z_]\w*)\s*:/gm
    let fieldMatch
    while ((fieldMatch = field.exec(match[1]))) add(fieldMatch[1])
  }

  return [...names].sort()
}

/// Build a CodeMirror CompletionSource for FGO.
export function fgoCompletionSource(context) {
  const word = context.matchBefore(/[\w]*/)
  if (!word || (word.from === word.to && !context.explicit)) return null

  const names = collectFgoNames(context.state.doc.toString())
  const options = [
    ...fgoKeywords.map((label) => ({ label, type: 'keyword' })),
    ...fgoOperators.map((label) => ({ label, type: 'operator' })),
    ...fgoPackages.map((label) => ({ label, type: 'namespace' })),
    ...names.map((label) => ({ label, type: 'variable' })),
  ]
  return {
    from: word.from,
    options,
    validFor: /^[\w]*$/,
  }
}
