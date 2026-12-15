<script setup lang="ts">
import type { SiteOverview } from '~/types/post'

const api = useApi()

const { data: resp } = await useAsyncData(
  'site-overview',
  () => api<{ data: SiteOverview }>('/api/v1/site/overview'),
  { default: () => null },
)

const o = computed<SiteOverview | null>(() => resp.value?.data ?? null)

const stats = computed(() => [
  { label: '已发布文章', value: o.value?.posts_total ?? 0, unit: '篇' },
  { label: '累计阅读', value: o.value?.views_total ?? 0, unit: '次' },
  { label: '内容领域', value: o.value?.tags_total ?? 0, unit: '个' },
])

const latest = computed(() => o.value?.latest ?? [])

const fmt = (iso: string | null) =>
  iso ? new Date(iso).toLocaleDateString('zh-CN', { month: '2-digit', day: '2-digit' }) : '--'

useHead({
  title: '贾晓宸 · AI 工程与安全研究',
  // 主页整页深色，连根元素一起改，避免过滚动时露出系统亮色底
  htmlAttrs: { class: 'home-root' },
})
</script>

<template>
  <div class="home">
    <HomeHero />

    <HomeStats :items="stats" />

    <HomeSkills />

    <HomeProjects />

    <section class="feed">
      <div class="wrap">
        <header class="sec-head">
          <p class="sec-label"><span>04</span> WRITING</p>
          <h2 class="sec-title">最近写了什么</h2>
          <NuxtLink to="/posts" class="more">全部文章 →</NuxtLink>
        </header>

        <p v-if="!latest.length" class="empty">
          还没有文章。到管理端发布第一篇后，这里会自动出现。
        </p>

        <ul v-else class="list">
          <li v-for="(p, i) in latest" :key="p.id">
            <NuxtLink :to="`/posts/${p.slug}`" class="row">
              <span class="no">{{ String(i + 1).padStart(2, '0') }}</span>
              <span class="date">{{ fmt(p.published_at) }}</span>
              <span class="ttl">{{ p.title }}</span>
              <span class="views">{{ p.views }} 阅读</span>
              <span class="go">→</span>
            </NuxtLink>
          </li>
        </ul>
      </div>
    </section>

    <section class="closing">
      <div class="wrap">
        <p class="kicker">NEXT</p>
        <h2>有想法，就从一篇文章开始</h2>
        <p class="sub">研究、工程与攻防过程的记录都在这里，欢迎从任意一篇读起。</p>
        <div class="cta">
          <NuxtLink to="/posts" class="btn solid">浏览全部文章</NuxtLink>
          <NuxtLink to="/search" class="btn line">搜索关键词</NuxtLink>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.home {
  background: #05060a;
}

/* 共享的区块头 */
.wrap {
  max-width: 1180px;
  margin: 0 auto;
  padding: 0 28px;
}

.sec-head {
  position: relative;
  max-width: 660px;
  margin-bottom: 36px;
}

.sec-label {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 0 0 16px;
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 11px;
  letter-spacing: 0.22em;
  color: #6d7484;
}

.sec-label span {
  color: #c6f24e;
}

.sec-title {
  margin: 0;
  font-size: clamp(26px, 3.4vw, 40px);
  font-weight: 800;
  letter-spacing: -0.03em;
  color: #eef1f6;
}

.more {
  position: absolute;
  right: 0;
  bottom: 6px;
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 12px;
  color: #8b93a5;
  text-decoration: none;
}

.more:hover {
  color: #c6f24e;
  text-decoration: none;
}

/* 文章流 */
.feed {
  background: #05060a;
  padding: 96px 0 104px;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
}

.empty {
  color: #6d7484;
  font-size: 14px;
}

.list {
  margin: 0;
  padding: 0;
  list-style: none;
  border-top: 1px solid rgba(255, 255, 255, 0.07);
}

.row {
  display: grid;
  grid-template-columns: 44px 62px 1fr auto 24px;
  align-items: center;
  gap: 18px;
  padding: 20px 12px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.07);
  text-decoration: none;
  transition: background 0.3s, padding 0.3s;
}

.row:hover {
  background: rgba(198, 242, 78, 0.045);
  padding-left: 20px;
  text-decoration: none;
}

.no,
.date {
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 12px;
  color: #4d5361;
}

.ttl {
  font-size: 16px;
  color: #dfe4ec;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.row:hover .ttl {
  color: #c6f24e;
}

.views {
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 11.5px;
  color: #6d7484;
}

.go {
  color: #4d5361;
  opacity: 0;
  transform: translateX(-6px);
  transition: opacity 0.3s, transform 0.3s;
}

.row:hover .go {
  opacity: 1;
  transform: none;
  color: #c6f24e;
}

/* 收尾 */
.closing {
  position: relative;
  padding: 112px 0 128px;
  background:
    radial-gradient(ellipse at 50% 0%, rgba(198, 242, 78, 0.1), transparent 62%),
    #080a0f;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
  text-align: center;
  overflow: hidden;
}

.kicker {
  margin: 0 0 18px;
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 11px;
  letter-spacing: 0.3em;
  color: #4ff0d0;
}

.closing h2 {
  margin: 0 0 16px;
  font-size: clamp(28px, 4vw, 46px);
  font-weight: 800;
  letter-spacing: -0.035em;
  color: #eef1f6;
}

.sub {
  margin: 0 0 36px;
  color: #8b93a5;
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
  background: #c6f24e;
  color: #0a0d05;
  box-shadow: 0 10px 30px -10px rgba(198, 242, 78, 0.7);
}

.btn.line {
  color: #e6ebf3;
  border: 1px solid rgba(255, 255, 255, 0.18);
  background: rgba(255, 255, 255, 0.03);
}

.btn.line:hover {
  border-color: rgba(198, 242, 78, 0.6);
}

@media (max-width: 820px) {
  .feed,
  .closing {
    padding: 72px 0;
  }

  .row {
    grid-template-columns: 32px 1fr auto;
    gap: 12px;
  }

  .date,
  .views {
    display: none;
  }

  .more {
    position: static;
    display: inline-block;
    margin-top: 14px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .row,
  .go {
    transition: none;
  }
}
</style>
