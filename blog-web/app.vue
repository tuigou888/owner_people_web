<script setup lang="ts">
const kw = ref('')
const { theme, toggle } = useTheme()
const { settings } = useSiteSettings()

interface HeaderNavItem {
  label: string
  href: string
}

const defaultHeaderNav: HeaderNavItem[] = [
  { label: '文章', href: '/posts' },
  { label: '归档', href: '/posts' },
  { label: '关于', href: '/#about' },
  { label: '联系', href: '/#contact' },
]

function parseHeaderNav(raw?: string): HeaderNavItem[] {
  if (!raw) return defaultHeaderNav
  try {
    const items = JSON.parse(raw)
    if (!Array.isArray(items)) return defaultHeaderNav
    const valid = items.filter((item): item is HeaderNavItem => {
      if (!item || typeof item.label !== 'string' || typeof item.href !== 'string') return false
      const label = item.label.trim()
      const href = item.href.trim()
      if (!label || label.length > 32 || !href || href.length > 300 || href.includes('\\')) return false
      if (href.startsWith('/') && !href.startsWith('//')) return true
      try {
        const url = new URL(href)
        return (url.protocol === 'http:' || url.protocol === 'https:') && !url.username && !url.password
      } catch {
        return false
      }
    }).map((item) => ({ label: item.label.trim(), href: item.href.trim() }))
    return valid
  } catch {
    return defaultHeaderNav
  }
}

const headerNav = computed(() => parseHeaderNav(settings.value?.header_nav))
const isExternalHref = (href: string) => /^https?:\/\//i.test(href)
const siteTitle = computed(() => settings.value?.site_title || '贾晓宸的技术博客')
// 页脚版权前缀：支持 {year} 占位符，未配置时使用默认前缀
const footerPrefix = computed(() => {
  const raw = (settings.value?.site_footer_prefix ?? '').trim()
  const tpl = raw || '© {year} 贾晓宸:// —'
  return tpl.replace(/\{year\}/g, String(new Date().getFullYear()))
})
// 旧默认文案视为未配置，平滑切换到新版页脚主文案
const footerText = computed(() => {
  const v = (settings.value?.site_footer || '').trim()
  if (!v || v === 'Nuxt 3 + Gin + PostgreSQL') return '用 ♥ 和过量的咖啡因构建于夜之城'
  return v
})
const footerQuote = computed(() => {
  const v = (settings.value?.site_footer_quote || '').trim()
  if (!v) return '未来已来，只是分布不均。'
  // 管理端已带「」时不再重复包裹
  return v.replace(/^「/, '').replace(/」$/, '')
})
const footerTokens = computed(() =>
  footerText.value
    .split(/([♥💗])/)
    .map((t) => t.trim())
    .filter(Boolean),
)
const isHeart = (token: string) => token === '♥' || token === '💗'
// 备案号：非空才显示
const icp = computed(() => settings.value?.icp || '')

// 运行时间：按建站日期计算，SSR 与客户端结果一致（用服务端时间基准避免水合差异）
const runtimeText = computed(() => {
  const started = settings.value?.site_started_at
  if (!started) return ''
  const startMs = Date.parse(`${started}T00:00:00+08:00`)
  if (Number.isNaN(startMs)) return ''
  const nowMs = Date.now()
  if (nowMs < startMs) return ''
  const days = Math.floor((nowMs - startMs) / 86400000)
  const years = Math.floor(days / 365)
  const restDays = days % 365
  if (years > 0) return restDays > 0 ? `${years} 年 ${restDays} 天` : `${years} 年`
  return `${days} 天`
})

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
          贾晓宸<span class="brand-dot">://</span>
        </NuxtLink>
        <nav class="site-nav" aria-label="主导航">
          <template v-for="(item, index) in headerNav" :key="`${item.href}-${index}`">
            <a
              v-if="isExternalHref(item.href)"
              :href="item.href"
              target="_blank"
              rel="noopener noreferrer"
              class="nav-link"
            >
              <span class="nav-prefix">//</span>{{ item.label }}
            </a>
            <NuxtLink v-else :to="item.href" class="nav-link">
              <span class="nav-prefix">//</span>{{ item.label }}
            </NuxtLink>
          </template>
          <form class="site-search" @submit.prevent="goSearch">
            <input v-model="kw" placeholder="搜索文章…" aria-label="搜索文章" />
          </form>
          <div class="system-status"><i /> SYSTEM ONLINE</div>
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
        <p class="footer-main">
          <span class="footer-copy">{{ footerPrefix }}</span>
          <span class="footer-tail">
            <template v-for="(token, i) in footerTokens" :key="i">
              <svg
                v-if="isHeart(token)"
                class="footer-heart"
                viewBox="0 0 24 24"
                aria-hidden="true"
              >
                <path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z" />
              </svg>
              <span v-else>{{ token }}</span>
            </template>
          </span>
        </p>
        <p class="footer-quote">「{{ footerQuote }}」</p>
        <p v-if="runtimeText || icp" class="footer-meta">
          <span v-if="runtimeText" class="footer-runtime">本站已运行 {{ runtimeText }}</span>
          <a
            v-if="icp"
            class="footer-icp"
            href="https://beian.miit.gov.cn/"
            target="_blank"
            rel="noopener noreferrer"
          >
            {{ icp }}
          </a>
        </p>
      </div>
    </footer>
  </div>
</template>
