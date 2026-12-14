import { readFile } from 'node:fs/promises'
import { createHighlighter } from '../../docs/node_modules/shiki/dist/index.mjs'
import goLanguage from '../../docs/node_modules/@shikijs/langs/dist/go.mjs'

const fgo = JSON.parse(await readFile(new URL('./fgo.tmLanguage.json', import.meta.url), 'utf8'))
const go = Array.isArray(goLanguage) ? goLanguage[0] : goLanguage
const highlighter = await createHighlighter({
  themes: ['github-dark'],
  langs: [go, fgo],
})

const code = `package main

import { Format, @"strconv" }

function parse(text: string) returns (value: int) throwable err {
    if using (recovered = recover()) {
        Format.PrintLine(recovered)
    }
    let values = int/[]{1, 2}
    if values is int/[] {
        value = from identity<int>(values[0])
    }
    predict {
        if (value != null) {
            Format.PrintLine(value)
        }
    }
}
`

const html = highlighter.codeToHtml(code, { lang: 'fgo', theme: 'github-dark' })
console.log(html)
console.log('\nFGO keyword matches:', (html.match(/keyword\.control\.fgo/g) || []).length)
