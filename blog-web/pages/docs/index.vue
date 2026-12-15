<script setup lang="ts">
const { data } = await useFetch('/docs-data')

const docs = computed(() => data.value?.docs ?? [])

const readMinutes = (words: number) => Math.max(1, Math.round(words / 400))

useHead(() => ({
  title: '文档中心',
  meta: [
    {
      name: 'description',
      content: '项目概览、部署与运维手册、搭建方案与落地复盘，全部来自仓库内的 Markdown 文档。',
    },
  ],
}))
</script>

<template>
  <main class="docs-page">
    <header class="docs-hero">
      <p class="docs-eyebrow">DOCS</p>
      <h1>文档中心</h1>
      <p class="docs-lead">
        这里存放这套博客系统的完整文档：从架构与代码结构，到上线、反代、备份、排障与监控。
        文档源文件是仓库里的 Markdown，随镜像一起构建，所以线上内容与代码永远同版本。
      </p>
    </header>

    <div class="docs-cards">
      <NuxtLink v-for="doc in docs" :key="doc.slug" :to="`/docs/${doc.slug}`" class="docs-card">
        <h2>{{ doc.title }}</h2>
        <p class="docs-card-desc">{{ doc.description }}</p>
        <p class="docs-card-meta">
          约 {{ readMinutes(doc.words) }} 分钟
          <span class="dot">·</span>
          {{ doc.sections }} 个小节
        </p>
      </NuxtLink>
    </div>

    <p v-if="!docs.length" class="empty">文档还在打包中，请稍后刷新。</p>
  </main>
</template>
