<script setup lang="ts">
const kw = ref('')
const { theme, toggle } = useTheme()
const { settings } = useSiteSettings()

const siteTitle = computed(() => settings.value?.site_title || '贾晓宸的技术博客')
const footerText = computed(() => settings.value?.site_footer || 'Nuxt 3 + Gin + PostgreSQL')

useHead(() => ({
  titleTemplate: (t?: string) => (t ? `${t} · ${siteTitle.value}` : siteTitle.value),
  meta: [
    {
      name: 'description',
      content:
        settings.value?.site_description ||
        '贾晓宸的个人技术博客，记录 AI 工程、安全研究与量化策略。',
    },
  ],
}))

function goSearch() {
  const k = kw.value.trim()
  if (!k) return
  navigateTo({ path: '/search', query: { q: k } })
  kw.value = ''
}
</script>

<template>
  <div class="app">
    <!-- 全站统一背景：固定最底层 z-index:-1，所有页面共享同一套视觉 -->
    <AppBackground />
    <header class="site-header">
      <div class="header-inner">
        <NuxtLink to="/" class="brand">
          贾晓宸<span class="brand-dot">.</span>
        </NuxtLink>
        <nav>
          <NuxtLink to="/">主页</NuxtLink>
          <NuxtLink to="/posts">文章</NuxtLink>
          <NuxtLink to="/docs">文档</NuxtLink>
          <form class="site-search" @submit.prevent="goSearch">
            <input v-model="kw" placeholder="搜索文章…" aria-label="搜索文章" />
          </form>
          <button
            type="button"
            class="theme-toggle"
            :aria-label="theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'"
            :title="theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'"
            @click="toggle"
          >
            <!-- 深色时显示太阳（点击变浅色），浅色时显示月亮 -->
            <svg v-if="theme === 'dark'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
              <circle cx="12" cy="12" r="4.2" />
              <path d="M12 2.6v2.2M12 19.2v2.2M2.6 12h2.2M19.2 12h2.2M5.4 5.4l1.6 1.6M17 17l1.6 1.6M18.6 5.4L17 7M7 17l-1.6 1.6" />
            </svg>
            <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
              <path d="M20.5 14.2A8.6 8.6 0 1 1 9.8 3.5a7 7 0 0 0 10.7 10.7Z" />
            </svg>
          </button>
        </nav>
      </div>
    </header>

    <NuxtPage />

    <footer class="site-footer">
      <div class="footer-inner">
        © {{ new Date().getFullYear() }} 贾晓宸 · {{ footerText }}
      </div>
    </footer>
  </div>
</template>
