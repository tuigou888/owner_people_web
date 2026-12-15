<script setup lang="ts">
import type { PostListResp } from '~/types/post'

const api = useApi()
const route = useRoute()
const page = computed(() => Math.max(1, Number(route.query.page) || 1))

const { data: resp, error } = await useAsyncData(
  `posts-page-${page.value}`,
  () => api<PostListResp>('/api/v1/posts', { query: { page: page.value } }),
  { watch: [page] },
)

const posts = computed(() => resp.value?.data ?? [])
const total = computed(() => resp.value?.total ?? 0)
const totalPages = computed(
  () => Math.max(1, Math.ceil(total.value / (resp.value?.page_size ?? 10))),
)

useHead({ title: '文章档案' })
</script>

<template>
  <main class="container">
    <p class="crumb">
      <NuxtLink to="/">← 回到主页</NuxtLink>
    </p>
    <h1 class="page-title">文章档案</h1>
    <p class="archive-meta">
      共 <strong>{{ total }}</strong> 篇 ·
      按发布时间倒序 · 第 {{ page }} / {{ totalPages }} 页
    </p>

    <div v-if="error" class="empty">
      <p>API 暂不可用，页面拿不到文章列表。</p>
      <p class="hint">
        先启动依赖与后端：<code>cd blog-api &amp;&amp; make infra</code>，另开终端
        <code>go run ./cmd/server</code>，然后刷新本页。
      </p>
    </div>
    <p v-else-if="!posts.length" class="empty">还没有文章，先到管理端发布第一篇。</p>

    <PostCard v-for="p in posts" :key="p.id" :post="p" />

    <nav v-if="totalPages > 1" class="pager">
      <NuxtLink
        v-if="page > 1"
        :to="{ path: '/posts', query: { page: page - 1 } }"
      >← 上一页</NuxtLink>
      <span v-else class="off">← 上一页</span>
      <span>{{ page }} / {{ totalPages }}</span>
      <NuxtLink
        v-if="page < totalPages"
        :to="{ path: '/posts', query: { page: page + 1 } }"
      >下一页 →</NuxtLink>
      <span v-else class="off">下一页 →</span>
    </nav>
  </main>
</template>

<style scoped>
.crumb {
  font-size: 13px;
  margin: 24px 0 0;
}
.archive-meta {
  color: var(--muted);
  font-size: 13px;
  margin: 4px 0 20px;
}
.archive-meta strong {
  color: var(--accent);
}

.hint {
  margin: 8px 0 0;
  font-size: 13px;
  color: var(--faint);
  line-height: 2;
}

.hint code {
  padding: 2px 7px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background: var(--field);
  color: var(--code-fg);
  font-family: var(--mono);
  font-size: 12.5px;
}
</style>
