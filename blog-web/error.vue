<script setup lang="ts">
import type { NuxtError } from '#app'

const props = defineProps<{ error: NuxtError }>()

const is404 = computed(() => props.error?.statusCode === 404)
const code = computed(() => props.error?.statusCode ?? 500)

useHead(() => ({ title: is404.value ? '页面不存在' : '服务异常' }))
</script>

<template>
  <div class="err-page">
    <AppBackground />
    <main class="err-main">
      <p class="kicker">ERROR {{ code }}</p>
      <h1>{{ is404 ? '这个页面不存在' : '服务开小差了' }}</h1>
      <p class="desc">
        {{ is404 ? '地址可能拼错了，或者这篇内容已被移除。' : '请稍后重试；如果一直这样，请联系站长。' }}
      </p>
      <div class="cta">
        <NuxtLink to="/" class="btn solid">← 回到主页</NuxtLink>
        <NuxtLink to="/posts" class="btn line">浏览文章</NuxtLink>
      </div>
    </main>
  </div>
</template>

<style scoped>
.err-page {
  min-height: 100vh;
  color: var(--fg);
}

.err-main {
  position: relative;
  z-index: 1;
  max-width: 640px;
  margin: 0 auto;
  padding: 18vh 28px 0;
  text-align: center;
}

.kicker {
  margin: 0 0 18px;
  font-family: var(--mono);
  font-size: 12px;
  letter-spacing: 0.3em;
  color: var(--aqua);
}

h1 {
  margin: 0 0 16px;
  font-size: clamp(30px, 5vw, 48px);
  font-weight: 800;
  letter-spacing: -0.03em;
}

.desc {
  margin: 0 0 36px;
  color: var(--muted);
  font-size: 15px;
}

.cta {
  display: flex;
  justify-content: center;
  flex-wrap: wrap;
  gap: 14px;
}

.btn {
  display: inline-flex;
  align-items: center;
  padding: 13px 26px;
  border-radius: 999px;
  font-size: 14.5px;
  font-weight: 600;
  text-decoration: none;
  transition: transform 0.25s cubic-bezier(0.2, 0.8, 0.2, 1), box-shadow 0.25s, background 0.25s;
}

.btn:hover {
  text-decoration: none;
  transform: translateY(-2px);
}

.btn.solid {
  background: var(--accent);
  color: var(--accent-ink);
  box-shadow: 0 10px 30px -10px var(--accent-a70);
}

.btn.line {
  color: var(--ghost-fg);
  border: 1px solid var(--ghost-border);
  background: var(--ghost-bg);
}

.btn.line:hover {
  border-color: var(--accent-a60);
}
</style>
