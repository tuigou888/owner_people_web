<script setup lang="ts">
const api = useApi()
const route = useRoute()
const router = useRouter()

const routeQ = computed(() => ((route.query.q as string) || '').trim())
const kw = ref(routeQ.value)

watch(routeQ, (v) => {
  kw.value = v
})

const { data: resp } = await useAsyncData(
  'search-results',
  async () => {
    if (!routeQ.value) return null
    return await api<any>('/api/v1/search', { query: { q: routeQ.value } })
  },
  { watch: [routeQ] },
)

const hits = computed<any[]>(() => resp.value?.data ?? [])
const total = computed(() => resp.value?.total ?? 0)

// 优先取 Meilisearch 的 _formatted 高亮字段
function fmt(h: any, field: string): string {
  return h._formatted?.[field] ?? h[field] ?? ''
}

function go() {
  const k = kw.value.trim()
  if (!k) return
  router.push({ path: '/search', query: { q: k } })
}

useHead(() => ({ title: routeQ.value ? `搜索：${routeQ.value}` : '搜索' }))
</script>

<template>
  <main class="container">
    <h1 class="page-title">搜索</h1>

    <form class="search-form" @submit.prevent="go">
      <input v-model="kw" placeholder="输入关键词，如：量化 / 攻防 / GORM" />
      <button type="submit">搜索</button>
    </form>

    <p v-if="routeQ" class="search-meta">「{{ routeQ }}」共 {{ total }} 条结果</p>
    <p v-if="routeQ && !hits.length" class="empty">没有找到相关文章。</p>

    <article v-for="h in hits" :key="h.id" class="result">
      <NuxtLink :to="`/posts/${h.slug}`" class="result-title" v-html="fmt(h, 'title')" />
      <p class="result-summary" v-html="fmt(h, 'summary')" />
    </article>
  </main>
</template>
