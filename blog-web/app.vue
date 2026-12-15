<script setup lang="ts">
const route = useRoute()
const kw = ref('')

// 主页是深色全屏落地页，页头页脚需要随之切换配色
const isHome = computed(() => route.path === '/')

function goSearch() {
  const k = kw.value.trim()
  if (!k) return
  navigateTo({ path: '/search', query: { q: k } })
  kw.value = ''
}
</script>

<template>
  <div class="app">
    <header class="site-header" :class="{ 'header-dark': isHome }">
      <div class="header-inner">
        <NuxtLink to="/" class="brand">
          贾晓宸<span class="brand-dot">.</span>
        </NuxtLink>
        <nav>
          <NuxtLink to="/">主页</NuxtLink>
          <NuxtLink to="/posts">文章</NuxtLink>
          <form class="site-search" @submit.prevent="goSearch">
            <input v-model="kw" placeholder="搜索文章…" aria-label="搜索文章" />
          </form>
        </nav>
      </div>
    </header>

    <NuxtPage />

    <footer class="site-footer" :class="{ 'footer-dark': isHome }">
      <div class="footer-inner">
        © {{ new Date().getFullYear() }} 贾晓宸 · Nuxt 3 + Gin + PostgreSQL
      </div>
    </footer>
  </div>
</template>
