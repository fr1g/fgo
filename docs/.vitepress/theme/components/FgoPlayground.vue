<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { fgoCompletionSource } from '../../../../atlas/fgo-completion.mjs'

const host = ref<HTMLElement | null>(null)
let view: { destroy: () => void } | undefined

const initial = `package main

import {
    Format,
}

class Servant {
    Name: string

    function Greet() returns (string) {
        return "hello " + this.Name
    }
}

function main() {
    let [name, count] = ["Artoria", 2]
    let servant = NewServant(name)
    Format.PrintLine(servant.Greet(), count)
}
`

onMounted(async () => {
  const { EditorView, basicSetup } = await import('codemirror')
  const { go } = await import('@codemirror/lang-go')
  const { autocompletion } = await import('@codemirror/autocomplete')
  view = new EditorView({
    doc: initial,
    extensions: [basicSetup, go(), autocompletion({ override: [fgoCompletionSource] })],
    parent: host.value!,
  })
})

onBeforeUnmount(() => view?.destroy())
</script>

<template>
  <div ref="host" class="fgo-playground"></div>
</template>

<style scoped>
.fgo-playground {
  border: 1px solid var(--vp-c-divider);
  border-radius: 8px;
  overflow: hidden;
  margin: 16px 0;
}
.fgo-playground :deep(.cm-editor) {
  min-height: 360px;
  font-size: 14px;
}
.fgo-playground :deep(.cm-scroller) {
  font-family: var(--vp-font-family-mono);
}
</style>
