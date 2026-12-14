<script setup lang="ts">
import DefaultTheme from 'vitepress/theme'

const { Layout } = DefaultTheme
</script>

<template>
  <Layout>
    <template #home-hero-image>
      <div class="fgo-hero-logo">
        <div class="fgo-logo-card rounded-xl shadow-xl bg-mist-700">
          <img src="/fgo-go.png" alt="FGO" />
        </div>
      </div>
    </template>
  </Layout>
</template>
