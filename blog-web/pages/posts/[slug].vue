<script setup lang="ts">
import type { Post } from '~/types/post'

const api = useApi()
const route = useRoute()

const { data: resp } = await useAsyncData(
  `post-${route.params.slug}`,
  () => api<{ data: Post }>(`/api/v1/posts/${route.params.slug}`),
)

const post = computed(() => resp.value?.data ?? null)

// 客户端增强：渲染 Mermaid 图表与 KaTeX 公式（SSR 不受影响）
const contentRef = ref<HTMLElement | null>(null)
const { render } = useRichRender()
onMounted(() => render(contentRef.value))

if (!post.value) {
  throw createError({ statusCode: 404, statusMessage: '文章不存在', fatal: true })
}

const fmt = (iso: string | null) =>
  iso ? new Date(iso).toLocaleDateString('zh-CN', { year: 'numeric', month: 'long', day: 'numeric' }) : ''

useHead(() => ({
  title: post.value!.title,
  meta: [
    { name: 'description', content: post.value!.summary || post.value!.title },
    { property: 'og:title', content: post.value!.title },
    { property: 'og:type', content: 'article' },
    { property: 'article:published_time', content: post.value!.published_at ?? '' },
  ],
}))
</script>

<template>
  <main v-if="post" class="container article">
    <header>
      <h1>{{ post.title }}</h1>
      <p class="meta">
        <span v-if="post.published_at">{{ fmt(post.published_at) }}</span>
        <span class="dot">·</span>
        <span>{{ post.views }} 次阅读</span>
        <span v-for="t in post.tags" :key="t.id" class="tag">{{ t.name }}</span>
      </p>
    </header>

    <!-- content_html 为管理端生成的受信内容；M2 接入 DOMPurify 白名单过滤 -->
    <div v-if="post.content_html" ref="contentRef" class="prose" v-html="post.content_html" />
    <div v-else class="prose"><p>{{ post.content_md }}</p></div>

    <Comments :slug="post.slug" />

    <p class="back"><NuxtLink to="/">← 返回首页</NuxtLink></p>
  </main>
</template>
