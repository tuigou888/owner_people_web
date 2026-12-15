<script setup lang="ts">
const route = useRoute()
const { data, error } = await useFetch(() => `/docs-data?slug=${route.params.slug}`)

if (error.value) {
  throw createError({ statusCode: 404, statusMessage: '文档不存在', fatal: true })
}

const docs = computed(() => data.value?.docs ?? [])
const doc = computed(() => data.value?.doc ?? null)

if (!doc.value) {
  throw createError({ statusCode: 404, statusMessage: '文档不存在', fatal: true })
}

useHead(() => ({
  title: doc.value?.title ?? '文档',
  meta: [{ name: 'description', content: doc.value?.description ?? '' }],
}))
</script>

<template>
  <main v-if="doc" class="docs-page docs-detail">
    <aside class="docs-side">
      <p class="docs-side-title">文档</p>
      <nav>
        <NuxtLink
          v-for="d in docs"
          :key="d.slug"
          :to="`/docs/${d.slug}`"
          :class="{ active: d.slug === doc.slug }"
        >
          {{ d.title }}
        </NuxtLink>
      </nav>

      <template v-if="doc.toc.length">
        <p class="docs-side-title docs-toc-title">本页目录</p>
        <nav class="docs-toc-list">
          <a
            v-for="item in doc.toc"
            :key="item.id"
            :href="`#${item.id}`"
            :class="['lvl-' + item.level]"
          >
            {{ item.text }}
          </a>
        </nav>
      </template>
    </aside>

    <article class="docs-article">
      <p class="docs-crumb"><NuxtLink to="/docs">文档中心</NuxtLink> / {{ doc.title }}</p>
      <div class="prose" v-html="doc.html" />
      <p class="back"><NuxtLink to="/docs">← 返回文档列表</NuxtLink></p>
    </article>
  </main>
</template>
