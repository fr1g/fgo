'use strict'

const test = require('node:test')
const assert = require('node:assert/strict')
const {
  FGO_KEYWORDS,
  collectSymbols,
  matchesPrefix,
  membersFor,
  filterText,
  BASIC_SYMBOLS,
} = require('./completion')

const source = `package main

import {
    Format as F,
    String,
    BufferIO as Buffer,
    @"strconv",
}

class Saber servantof Go realize Greeter {
    Rank: int
    function Greet(text: string) returns (string) {
        let [name, count = 2] = ["a", 1]
        return text
    }
}

function main() {
    let value: int = 1
    var (left, right): string
    var other: string = "x"
}
`

test('collects lexical FGO names', () => {
  const symbols = collectSymbols(source)
  for (const name of ['Rank', 'name', 'count', 'text', 'value', 'left', 'right', 'other']) {
    assert.ok(symbols.variables.has(name), name)
  }
  assert.ok(symbols.functions.has('Greet'))
  assert.ok(symbols.functions.has('main'))
  assert.ok(symbols.classes.has('Saber'))
  assert.ok(symbols.packages.has('Format'))
  assert.ok(symbols.packages.has('F'))
  assert.ok(symbols.packages.has('String'))
  assert.ok(symbols.packages.has('BufferIO'))
  assert.ok(symbols.packages.has('Buffer'))
  assert.ok(symbols.packages.has('strconv'))
})

test('includes current FGO keywords', () => {
  for (const keyword of ['self', 'this', 'async', 'dispatch', 'callback', 'alike']) {
    assert.ok(FGO_KEYWORDS.includes(keyword), keyword)
  }
})

test('matches prefixes without case', () => {
  assert.equal(matchesPrefix('Format', 'FO'), true)
  assert.equal(matchesPrefix('Format', 'zz'), false)
  assert.equal(filterText('FO', 'Format'), 'FOrmat')
})

test('provides package members', () => {
  assert.ok(membersFor('Format').includes('PrintLine'))
  assert.ok(membersFor('Format').includes('ReadLine'))
  assert.ok(membersFor('Format').includes('CollectTextParsed'))
  assert.ok(membersFor('Format').includes('ReaderScan'))
  assert.ok(membersFor('String').includes('ToUpper'))
  assert.ok(membersFor('BufferIO').includes('NewScanner'))
  assert.ok(membersFor('OS').includes('Input'))
  assert.ok(membersFor('OS').includes('Output'))
  assert.ok(membersFor('OS').includes('ErrorOutput'))
  assert.deepEqual(membersFor('Unknown'), [])
})

test('provides conditional snippets', () => {
  assert.ok(BASIC_SYMBOLS.some((symbol) => symbol.label === '??'))
  assert.ok(BASIC_SYMBOLS.some((symbol) => symbol.label.includes('?')))
  assert.ok(BASIC_SYMBOLS.some((symbol) => symbol.detail === '模板字符串'))
})
