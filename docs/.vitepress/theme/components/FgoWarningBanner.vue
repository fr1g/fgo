<script setup lang="ts">
import { useData } from 'vitepress'
import { onBeforeUnmount, onMounted, ref } from 'vue'

const { lang } = useData()
const banner = ref<HTMLElement | null>(null)
let observer: ResizeObserver | undefined

function updateLayoutHeight() {
  if (!banner.value) {
    return
  }
  document.documentElement.style.setProperty(
    '--vp-layout-top-height',
    `${banner.value.getBoundingClientRect().height}px`,
  )
}

onMounted(() => {
  updateLayoutHeight()
  observer = new ResizeObserver(updateLayoutHeight)
  if (banner.value) {
    observer.observe(banner.value)
  }
  window.addEventListener('resize', updateLayoutHeight)
})

onBeforeUnmount(() => {
  observer?.disconnect()
  window.removeEventListener('resize', updateLayoutHeight)
  document.documentElement.style.removeProperty('--vp-layout-top-height')
})
</script>

<template>
  <div ref="banner" class="fgo-warning-banner" role="note">
    <template v-if="lang.startsWith('zh')">
      FGO可能会大规模变更：我也是Go初学者，得彻底搞明白咕咕嘎嘎的邪恶设计才能转换成善良的FGO，不仅是某些语法，更包括找到更准确、合适的常用库新的标准命名。
    </template>
    <template v-else>
      FGO may change significantly: I am also a Go beginner, and I still need to fully understand Go's evil design before I can transform it into a kind FGO, not only grammar but also finding more accurate, suitable standard names for common libraries.
    </template>
  </div>
</template>
