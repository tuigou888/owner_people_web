<script setup lang="ts">
import type { PostListResp } from '~/types/post'

const api = useApi()
const route = useRoute()
const page = computed(() => Math.max(1, Number(route.query.page) || 1))

const { data: resp, error, pending, refresh } = await useAsyncData(
  `posts-page-${page.value}`,
  () => api<PostListResp>('/api/v1/posts', { query: { page: page.value } }),
  { watch: [page], retry: 2 },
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
      <p>文章列表加载失败，请稍后重试。</p>
      <p class="hint">如果刚完成部署或网络抖动，稍等几秒再试即可恢复。</p>
      <button type="button" class="retry" :disabled="pending" @click="refresh()">
        {{ pending ? '正在重新加载…' : '重新加载' }}
      </button>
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

.retry {
  margin-top: 14px;
  padding: 7px 20px;
  border: 1px solid var(--border-strong);
  border-radius: 8px;
  background: var(--accent);
  color: var(--accent-ink);
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.retry:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
