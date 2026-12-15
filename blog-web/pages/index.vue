<script setup lang="ts">
import type { PostListResp } from '~/types/post'

const api = useApi()
const route = useRoute()
const page = computed(() => Math.max(1, Number(route.query.page) || 1))

const { data: resp, error } = await useAsyncData(
  'posts',
  () => api<PostListResp>('/api/v1/posts', { query: { page: page.value } }),
  { watch: [page] },
)

const posts = computed(() => resp.value?.data ?? [])
const total = computed(() => resp.value?.total ?? 0)
const totalPages = computed(
  () => Math.max(1, Math.ceil(total.value / (resp.value?.page_size ?? 10))),
)

useHead({ title: '首页' })
</script>

<template>
  <main class="container">
    <h1 class="page-title">最新文章</h1>

    <p v-if="error" class="empty">API 暂不可用：{{ error.message }}</p>
    <p v-else-if="!posts.length" class="empty">还没有文章，先到管理端发布第一篇。</p>

    <PostCard v-for="p in posts" :key="p.id" :post="p" />

    <nav v-if="totalPages > 1" class="pager">
      <NuxtLink :to="{ query: { page: page - 1 } }" :class="{ off: page <= 1 }">← 上一页</NuxtLink>
      <span>{{ page }} / {{ totalPages }}</span>
      <NuxtLink :to="{ query: { page: page + 1 } }" :class="{ off: page >= totalPages }">下一页 →</NuxtLink>
    </nav>
  </main>
</template>
