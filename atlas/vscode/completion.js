'use strict'

const FGO_KEYWORDS = [
  'class', 'servantof', 'realize', 'commandspell', 'self', 'this', 'async', 'dispatch', 'callback', 'alike',
  'function', 'channel', 'let', 'catch', 'as',
  'returns', 'throws', 'throwable', 'void',
  'while', 'predict', 'null', 'from', 'using', 'is', 'out',
  'break', 'case', 'chan', 'const', 'continue', 'default',
  'defer', 'else', 'fallthrough', 'for', 'func', 'go', 'goto',
  'if', 'import', 'interface', 'map', 'package', 'range',
  'return', 'select', 'struct', 'switch', 'type', 'var',
]

const PACKAGE_MEMBERS = {
  Format: [
    'ReadLine', 'PrintLine', 'PrintFormatted', 'ErrorFormatted',
    'FormatText', 'FormatValue', 'FormatLine',
    'Write', 'WriteLine', 'WriteFormatted',
    'ScanFormatted', 'ScanLine', 'ReaderScan', 'ReaderScanFormatted', 'ReaderScanLine',
    'CollectTextParsed', 'CollectTextFormattedParsed', 'CollectTextLineParsed',
    'AppendFormatted', 'AppendLine',
  ],
  String: ['ToUpper', 'ToLower', 'Contains', 'HasPrefix', 'HasSuffix', 'Index', 'LastIndex', 'Split', 'Join', 'Replace', 'ReplaceAll', 'Repeat', 'TrimSpace', 'Trim', 'TrimPrefix', 'TrimSuffix', 'Fields', 'Count'],
  Text: ['ToInteger', 'ToFloat', 'ParseInt', 'ParseFloat', 'ToString', 'FormatInt', 'FormatFloat', 'Quote', 'Unquote'],
  OS: ['Args', 'Exit', 'Input', 'Output', 'ErrorOutput', 'GetEnvironmentVariable', 'SetEnvironmentVariable', 'LookupEnvironmentVariable', 'EnvironmentVariables', 'GetWorkingDirectory', 'ChangeDirectory', 'CreateDirectory', 'CreateDirectories', 'CreateTemporaryDirectory', 'CreateTemporaryFile', 'ReadFile', 'WriteFile', 'Stat'],
  BufferIO: ['NewReader', 'NewWriter', 'NewScanner', 'NewReadWriter', 'Reader', 'Writer', 'Scanner', 'ReadWriter', 'SplitFunc', 'ScanLines', 'MaxScanTokenSize'],
  IO: ['Copy', 'ReadAll', 'ReadFull', 'WriteString'],
  File: ['Open', 'Create', 'ReadFile', 'WriteFile', 'Remove', 'Mkdir', 'MkdirAll', 'Stat'],
  Path: ['Join', 'Base', 'Dir', 'Ext', 'Clean', 'Abs', 'Rel'],
  Time: ['Now', 'Sleep', 'Since', 'Unix', 'Parse'],
  Errors: ['New', 'Is', 'As', 'Unwrap', 'Join'],
  Sync: ['Mutex', 'RWMutex', 'WaitGroup', 'Once'],
}

const BASIC_SYMBOLS = [
  { label: '()', insertText: '($1)', detail: '括号' },
  { label: '{}', insertText: '{ $1 }', detail: '代码块' },
  { label: '[]', insertText: '[$1]', detail: '方括号' },
  { label: '""', insertText: '"$1"', detail: '字符串' },
  { label: '``', insertText: '`$1`', detail: '反引号字符串' },
  { label: '@`...`@', insertText: '@`\n${1}\n`@', detail: '原生 Go 块' },
  { label: '$`...`', insertText: '\\$`$1`', detail: '模板字符串' },
  { label: '??', insertText: '??', detail: '空值合并（仅 let/赋值）' },
  { label: 'cond ? a : b', insertText: 'var ${1:string} ${2:name} = ${3:cond} ? ${4:true} : ${5:false}', detail: '三元表达式（显式类型 var）' },
]

function addName(set, name) {
  if (!name || name === '_' || !/^[A-Za-z_]\w*$/.test(name)) return
  set.add(name)
}

function addPatternNames(set, text, pattern, group) {
  let match
  while ((match = pattern.exec(text))) addName(set, match[group])
}

function parseParamList(set, params) {
  for (const part of params.split(',')) {
    const value = part.trim()
    if (!value) continue
    const colon = value.split(':')[0].trim()
    if (colon && /^[A-Za-z_]\w*$/.test(colon)) {
      addName(set, colon)
      continue
    }
    const words = value.split(/\s+/).filter(Boolean)
    if (words.length >= 2) addName(set, words[words.length - 1])
  }
}

function parsePatternList(set, pattern) {
  for (const part of pattern.split(',')) {
    let value = part.trim()
    if (!value) continue
    value = value.replace(/^\.\.\./, '')
    value = value.split('=')[0].split(':')[0].trim()
    addName(set, value)
  }
}

/**
 * Lexically collect FGO names. This is intentionally not a real scope analyzer.
 * @param {string} text
 */
function collectSymbols(text) {
  const variables = new Set()
  const functions = new Set()
  const classes = new Set()
  const types = new Set()
  const packages = new Set(Object.keys(PACKAGE_MEMBERS))

  addPatternNames(variables, text, /\b(?:let|var|const)\s+([A-Za-z_]\w*)/g, 1)
  addPatternNames(variables, text, /\b(?:let|var|const)\s+[A-Za-z_][\w./[\]]*\s+([A-Za-z_]\w*)/g, 1)

  let match
  const patterns = /\b(?:let|var|const)\s*\[([^\]]+)\]/g
  while ((match = patterns.exec(text))) parsePatternList(variables, match[1])

  const nameGroups = /\b(?:var|const)\s*\(([^)]+)\)\s*:/g
  while ((match = nameGroups.exec(text))) parsePatternList(variables, match[1])

  const params = /\b(?:function|func)\s+[A-Za-z_]\w*\s*\(([^)]*)\)/g
  while ((match = params.exec(text))) parseParamList(variables, match[1])

  addPatternNames(functions, text, /\b(?:function|func)\s+([A-Za-z_]\w*)/g, 1)
  addPatternNames(classes, text, /\bclass\s+([A-Za-z_]\w*)/g, 1)
  addPatternNames(types, text, /\btype\s+([A-Za-z_]\w*)/g, 1)

  const classBodies = /\bclass\s+[A-Za-z_]\w*[^{]*\{([\s\S]*?)\}/g
  while ((match = classBodies.exec(text))) {
    addPatternNames(variables, match[1], /^\s*([A-Za-z_]\w*)\s*:/gm, 1)
  }

  const structBodies = /\bstruct\s*\{([\s\S]*?)\}/g
  while ((match = structBodies.exec(text))) {
    addPatternNames(variables, match[1], /^\s*([A-Za-z_]\w*)\s*:/gm, 1)
  }

  const imports = /\bimport\s*\{([\s\S]*?)\}/g
  while ((match = imports.exec(text))) {
    for (const part of match[1].split(',')) {
      const item = part.trim()
      if (!item) continue
      const alias = item.match(/^(.+?)\s+as\s+([A-Za-z_]\w*)$/)
      if (alias) {
        const base = alias[1].trim().replace(/^@/, '').replace(/^"|"$/g, '')
        if (/^[A-Za-z_]\w*$/.test(base)) packages.add(base)
        packages.add(alias[2])
        continue
      }
      const name = item.replace(/^@/, '').replace(/^"|"$/g, '')
      if (/^[A-Za-z_]\w*$/.test(name)) packages.add(name)
    }
  }

  const nativeImports = /\bimport\s+"([^"]+)"/g
  while ((match = nativeImports.exec(text))) {
    const path = match[1]
    const alias = path.split('/').pop()
    if (alias && /^[A-Za-z_]\w*$/.test(alias)) packages.add(alias)
  }

  return { variables, functions, classes, types, packages }
}

function matchesPrefix(label, prefix) {
  return !prefix || label.toLowerCase().startsWith(prefix.toLowerCase())
}

function filterText(prefix, label) {
  if (!prefix) return label
  if (label.toLowerCase().startsWith(prefix.toLowerCase())) {
    return prefix + label.slice(prefix.length)
  }
  return label
}

function membersFor(base) {
  return PACKAGE_MEMBERS[base] || []
}

module.exports = {
  FGO_KEYWORDS,
  PACKAGE_MEMBERS,
  BASIC_SYMBOLS,
  collectSymbols,
  matchesPrefix,
  filterText,
  membersFor,
}
