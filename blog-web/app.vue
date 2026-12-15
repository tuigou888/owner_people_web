<script setup lang="ts">
const kw = ref('')

function goSearch() {
  const k = kw.value.trim()
  if (!k) return
  navigateTo({ path: '/search', query: { q: k } })
  kw.value = ''
}
</script>

<template>
  <div class="app">
    <header class="site-header">
      <div class="container header-inner">
        <NuxtLink to="/" class="brand">贾晓宸的技术博客</NuxtLink>
        <nav>
          <NuxtLink to="/">首页</NuxtLink>
          <form class="site-search" @submit.prevent="goSearch">
            <input v-model="kw" placeholder="搜索文章…" aria-label="搜索文章" />
          </form>
        </nav>
      </div>
    </header>
    <NuxtPage />
    <footer class="site-footer">
      <div class="container">© {{ new Date().getFullYear() }} · Powered by Nuxt 3 + Gin</div>
    </footer>
  </div>
</template>
