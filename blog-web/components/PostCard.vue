<script setup lang="ts">
import type { Post } from '~/types/post'

defineProps<{ post: Post }>()

const fmt = (iso: string | null) =>
  iso ? new Date(iso).toLocaleDateString('zh-CN') : ''
</script>

<template>
  <article class="post-card">
    <NuxtLink :to="`/posts/${post.slug}`" class="title">{{ post.title }}</NuxtLink>
    <p class="meta">
      <span v-if="post.published_at">{{ fmt(post.published_at) }}</span>
      <span class="dot">·</span>
      <span>{{ post.views }} 次阅读</span>
      <span v-for="t in post.tags" :key="t.id" class="tag">{{ t.name }}</span>
    </p>
    <p v-if="post.summary" class="summary">{{ post.summary }}</p>
  </article>
</template>
