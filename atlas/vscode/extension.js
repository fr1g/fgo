'use strict'

const vscode = require('vscode')
const {
  FGO_KEYWORDS,
  PACKAGE_MEMBERS,
  BASIC_SYMBOLS,
  collectSymbols,
  matchesPrefix,
  filterText,
  membersFor,
} = require('./completion')

function rangeFor(position, prefix) {
  return new vscode.Range(position.translate(0, -prefix.length), position)
}

function item(label, kind, detail, prefix, sortText, insertText, isSnippet) {
  const completion = new vscode.CompletionItem(label, kind)
  completion.detail = detail
  completion.filterText = filterText(prefix, label)
  completion.sortText = sortText
  if (insertText !== undefined) {
    completion.insertText = insertText
    if (isSnippet) completion.insertTextFormat = vscode.InsertTextFormat.Snippet
  }
  return completion
}

function memberItems(base, prefix) {
  const members = membersFor(base)
  if (members.length === 0) return undefined
  const items = []
  for (const member of members) {
    if (!matchesPrefix(member, prefix)) continue
    items.push(item(member, vscode.CompletionItemKind.Method, `${base}.${member}`, prefix, `0_${member}`))
  }
  return items
}

function provideCompletionItems(document, position, token, context) {
  const line = document.lineAt(position.line).text
  const linePrefix = line.slice(0, position.character)
  const selector = linePrefix.match(/([A-Za-z_]\w*)\.([A-Za-z_]\w*)?$/)

  if (selector) {
    const items = memberItems(selector[1], selector[2] || '')
    if (items) {
      const memberRange = document.getWordRangeAtPosition(position, /[A-Za-z_]\w*/) || rangeFor(position, '')
      for (const completion of items) completion.range = memberRange
      return new vscode.CompletionList(items, false)
    }
    return undefined
  }

  const wordRange = document.getWordRangeAtPosition(position, /[A-Za-z_]\w*/)
  const prefix = wordRange ? document.getText(wordRange) : ''
  const range = wordRange || rangeFor(position, '')
  const symbols = collectSymbols(document.getText())
  const items = []
  const seen = new Set()

  const push = (label, kind, detail, sortText, insertText, isSnippet) => {
    if (!matchesPrefix(label, prefix)) return
    const key = label.toLowerCase()
    if (seen.has(key)) return
    seen.add(key)
    const completion = item(label, kind, detail, prefix, sortText, insertText, isSnippet)
    completion.range = range
    items.push(completion)
  }

  for (const keyword of FGO_KEYWORDS) {
    push(keyword, vscode.CompletionItemKind.Keyword, 'FGO 关键字', `0_${keyword}`)
  }
  for (const name of [...symbols.variables].sort()) {
    push(name, vscode.CompletionItemKind.Variable, '局部名字', `1_${name}`)
  }
  for (const name of [...symbols.functions].sort()) {
    push(name, vscode.CompletionItemKind.Function, '函数', `2_${name}`)
  }
  for (const name of [...symbols.classes].sort()) {
    push(name, vscode.CompletionItemKind.Class, 'class', `2_${name}`)
  }
  for (const name of [...symbols.types].sort()) {
    push(name, vscode.CompletionItemKind.Struct, '类型', `2_${name}`)
  }
  for (const name of [...symbols.packages].sort()) {
    push(name, vscode.CompletionItemKind.Module, '包名', `3_${name}`)
  }

  const explicit = context && context.triggerKind === vscode.CompletionTriggerKind.Invoke
  if (explicit && prefix === '') {
    for (const symbol of BASIC_SYMBOLS) {
      push(symbol.label, vscode.CompletionItemKind.Snippet, symbol.detail, `4_${symbol.label}`, symbol.insertText, true)
    }
  }

  return new vscode.CompletionList(items, false)
}

function activate(context) {
  const selector = { language: 'fgo', scheme: 'file' }
  const provider = vscode.languages.registerCompletionItemProvider(selector, {
    provideCompletionItems,
  }, '.')
  context.subscriptions.push(provider)
}

function deactivate() {}

module.exports = { activate, deactivate }
