<script setup lang="ts">
import type { SiteOverview } from '~/types/post'

const api = useApi()
const { capabilities, projects, skillsTitle, projectsTitle } = useHomeShowcase()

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
const allTags = computed(() => [...new Set(capabilities.value.flatMap((item) => item.tags))])

const fmt = (iso: string | null) =>
  iso ? new Date(iso).toLocaleDateString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit' }) : '--'

useHead({ title: '贾晓宸 · AI 工程与安全研究' })
</script>

<template>
  <div class="home">
    <HomeHero />
    <HomeStats :items="stats" />

    <main class="home-layout" id="posts">
      <section class="feed" aria-labelledby="feed-title">
        <header class="sec-head">
          <div>
            <p class="sec-label"><span class="mark">▮</span><span class="no">01</span> LATEST_TRANSMISSIONS</p>
            <h2 id="feed-title" class="sec-title">最新传输</h2>
          </div>
          <NuxtLink to="/posts" class="more">全部文章 <span aria-hidden="true">↗</span></NuxtLink>
        </header>

        <p v-if="!latest.length" class="empty">
          还没有文章。到管理端发布第一篇后，这里会自动出现。
        </p>

        <div v-else class="post-list">
          <article v-for="(p, i) in latest" :key="p.id" class="post" :class="{ featured: i === 0 }">
            <span v-if="i === 0" class="badge">LATEST</span>
            <div class="post-meta">
              <span class="post-no">{{ String(i + 1).padStart(2, '0') }}</span>
              <time>{{ fmt(p.published_at) }}</time>
              <span class="views">{{ p.views.toLocaleString('zh-CN') }} 次读取</span>
            </div>
            <h3><NuxtLink :to="`/posts/${p.slug}`">{{ p.title }}</NuxtLink></h3>
            <p class="summary">{{ p.summary || '本文暂未提供摘要，进入文章查看完整内容。' }}</p>
            <NuxtLink :to="`/posts/${p.slug}`" class="read-link">读取全文 <span aria-hidden="true">→</span></NuxtLink>
          </article>
        </div>

        <NuxtLink to="/posts" class="archive-link">打开文章档案 <span aria-hidden="true">→</span></NuxtLink>
      </section>

      <aside class="sidebar" aria-label="关于与项目">
        <section id="about" class="panel profile-panel">
          <p class="panel-label">// OPERATOR_PROFILE</p>
          <div class="profile-head">
            <div class="avatar" aria-hidden="true">贾</div>
            <div>
              <h2>贾晓宸</h2>
              <p class="handle">AI ENGINEERING / SECURITY</p>
            </div>
          </div>
          <p class="bio">研究生在读。把大模型工程、攻击面分析与量化策略，拆成能跑、能测、能复盘的系统，然后写下来。</p>
          <div class="profile-status"><i /> SIGNAL ACTIVE <span>·</span> 持续构建中</div>
        </section>

        <section class="panel capability-panel">
          <header class="panel-heading">
            <p class="panel-label">// CAPABILITY_MAP</p>
            <h2>{{ skillsTitle }}</h2>
          </header>
          <ul class="capability-list">
            <li v-for="(item, i) in capabilities" :key="`${item.title}-${i}`">
              <span class="cap-no">{{ String(i + 1).padStart(2, '0') }}</span>
              <span>{{ item.title }}</span>
            </li>
          </ul>
          <div class="tags" aria-label="技术标签">
            <span v-for="tag in allTags" :key="tag">{{ tag }}</span>
          </div>
        </section>

        <section class="panel projects-panel">
          <header class="panel-heading">
            <p class="panel-label">// RUNNING_SYSTEMS</p>
            <h2>{{ projectsTitle }}</h2>
          </header>
          <ul class="project-list">
            <li v-for="(project, i) in projects" :key="`${project.name}-${i}`">
              <div class="project-index">SYS_{{ String(i + 1).padStart(2, '0') }}</div>
              <a v-if="project.github" :href="project.github" target="_blank" rel="noopener noreferrer" class="project-name">
                {{ project.name }} <span aria-hidden="true">↗</span>
              </a>
              <span v-else class="project-name">{{ project.name }}</span>
              <p>{{ project.kicker }}</p>
            </li>
          </ul>
        </section>

        <section id="contact" class="panel channels-panel">
          <p class="panel-label">// CHANNELS</p>
          <NuxtLink to="/search" class="channel-link">
            <span>站内检索</span><span class="channel-value">/search ↗</span>
          </NuxtLink>
          <NuxtLink to="/posts" class="channel-link">
            <span>文章归档</span><span class="channel-value">/posts ↗</span>
          </NuxtLink>
          <div class="system-state"><span>theme</span><b>CYBERPUNK / PAPER</b></div>
        </section>
      </aside>
    </main>

    <section class="closing">
      <div class="closing-inner">
        <p class="kicker">// NEXT_TRANSMISSION</p>
        <h2>有想法，就从一篇文章开始</h2>
        <p class="closing-copy">研究、工程与攻防过程的记录都在这里，欢迎从任意一篇读起。</p>
        <div class="cta">
          <NuxtLink to="/posts" class="btn solid">进入数据流 <span aria-hidden="true">→</span></NuxtLink>
          <NuxtLink to="/search" class="btn line">检索信号</NuxtLink>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.home {
  background: transparent;
}

.home-layout {
  max-width: 1180px;
  margin: 0 auto;
  padding: 88px 28px 100px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 318px;
  align-items: start;
  gap: 34px;
}

.feed {
  min-width: 0;
}

.sec-head {
  display: flex;
  align-items: end;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 28px;
}

.sec-label,
.panel-label,
.project-index,
.post-meta,
.channel-value,
.system-state {
  font-family: var(--mono);
}

.sec-label {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 0 0 11px;
  color: var(--faint);
  font-size: 10px;
  letter-spacing: 0.17em;
}

.mark {
  color: var(--pink);
}

.no {
  color: var(--accent);
}

.sec-title {
  margin: 0;
  color: var(--fg-strong);
  font-size: clamp(25px, 3vw, 36px);
  font-weight: 800;
  letter-spacing: -0.04em;
}

.more,
.archive-link {
  color: var(--aqua);
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: 0.04em;
  text-decoration: none;
  white-space: nowrap;
}

.more:hover,
.archive-link:hover {
  color: var(--accent);
  text-decoration: none;
  text-shadow: 0 0 12px var(--accent-a40);
}

.post-list {
  display: grid;
  gap: 14px;
}

.post {
  position: relative;
  padding: 23px 24px 21px;
  border: 1px solid var(--border);
  clip-path: polygon(var(--corner-cut) 0, 100% 0, 100% calc(100% - var(--corner-cut)), calc(100% - var(--corner-cut)) 100%, 0 100%, 0 var(--corner-cut));
  background: var(--card-grad), var(--glass-bg);
  transition: border-color 0.24s, transform 0.24s, box-shadow 0.24s;
}

.post:hover {
  transform: translateX(4px);
  border-color: var(--aqua-a32);
  box-shadow: 0 0 25px var(--aqua-a12), inset 0 0 24px var(--accent-a04);
}

.post.featured {
  border-color: var(--accent-a32);
  background: linear-gradient(125deg, var(--accent-a08), transparent 52%), var(--glass-bg);
}

.post.featured:hover {
  border-color: var(--accent-a60);
  box-shadow: 0 0 28px var(--accent-a12);
}

.badge {
  position: absolute;
  top: 0;
  right: 0;
  padding: 4px 11px;
  background: var(--accent);
  color: var(--accent-ink);
  font-family: var(--mono);
  font-size: 9px;
  letter-spacing: 0.13em;
  font-weight: 700;
}

.post-meta {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 10px;
  color: var(--faint);
  font-size: 10px;
  letter-spacing: 0.04em;
}

.post-no {
  color: var(--pink);
}

.post h3 {
  margin: 0 0 9px;
  padding-right: 62px;
  font-size: clamp(17px, 2vw, 21px);
  line-height: 1.5;
}

.post h3 a {
  color: var(--fg-strong);
  text-decoration: none;
}

.post h3 a:hover {
  color: var(--accent);
  text-decoration: none;
}

.summary {
  margin: 0;
  color: var(--muted);
  font-size: 13px;
  line-height: 1.8;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
}

.read-link {
  display: inline-flex;
  gap: 7px;
  margin-top: 14px;
  color: var(--aqua);
  font-family: var(--mono);
  font-size: 10px;
  letter-spacing: 0.08em;
  text-decoration: none;
}

.read-link:hover {
  color: var(--accent);
  text-decoration: none;
}

.archive-link {
  display: inline-block;
  margin-top: 23px;
}

.empty {
  padding: 24px;
  border: 1px dashed var(--border-strong);
  color: var(--muted);
  font-size: 14px;
}

.sidebar {
  display: grid;
  gap: 16px;
}

.panel {
  min-width: 0;
  padding: 20px;
  border: 1px solid var(--border);
  clip-path: polygon(var(--corner-cut-sm) 0, 100% 0, 100% calc(100% - var(--corner-cut-sm)), calc(100% - var(--corner-cut-sm)) 100%, 0 100%, 0 var(--corner-cut-sm));
  background: var(--card-grad), var(--glass-bg);
}

.panel-label {
  margin: 0 0 15px;
  color: var(--aqua);
  font-size: 9px;
  letter-spacing: 0.15em;
}

.profile-head {
  display: flex;
  align-items: center;
  gap: 13px;
}

.avatar {
  display: grid;
  width: 48px;
  height: 48px;
  flex: 0 0 auto;
  place-items: center;
  border: 1px solid var(--accent-a60);
  clip-path: polygon(50% 0, 100% 25%, 100% 75%, 50% 100%, 0 75%, 0 25%);
  color: var(--accent);
  background: var(--accent-a08);
  font-size: 19px;
  font-weight: 700;
  text-shadow: 0 0 12px var(--accent-a40);
}

.profile-head h2 {
  margin: 0 0 3px;
  color: var(--fg-strong);
  font-size: 17px;
}

.handle {
  margin: 0;
  color: var(--faint);
  font-family: var(--mono);
  font-size: 8px;
  letter-spacing: 0.07em;
}

.bio {
  margin: 15px 0;
  color: var(--muted);
  font-size: 12px;
  line-height: 1.8;
}

.profile-status {
  display: flex;
  align-items: center;
  gap: 7px;
  padding-top: 12px;
  border-top: 1px solid var(--border);
  color: var(--faint);
  font-family: var(--mono);
  font-size: 9px;
  letter-spacing: 0.03em;
}

.profile-status i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 9px var(--accent-a70);
}

.profile-status span {
  color: var(--pink);
}

.panel-heading .panel-label {
  margin-bottom: 8px;
}

.panel-heading h2 {
  margin: 0;
  color: var(--fg-strong);
  font-size: 16px;
}

.capability-list,
.project-list {
  list-style: none;
  margin: 14px 0 0;
  padding: 0;
}

.capability-list li {
  display: flex;
  gap: 11px;
  padding: 8px 0;
  border-top: 1px dashed var(--border);
  color: var(--fg-dim);
  font-size: 12px;
}

.cap-no {
  color: var(--pink);
  font-family: var(--mono);
  font-size: 10px;
}

.tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 13px;
}

.tags span {
  padding: 3px 7px;
  border: 1px solid var(--accent-a16);
  color: var(--accent);
  font-family: var(--mono);
  font-size: 9px;
  line-height: 1.5;
}

.project-list {
  display: grid;
  gap: 0;
}

.project-list li {
  padding: 11px 0 10px;
  border-top: 1px dashed var(--border);
}

.project-index {
  margin-bottom: 4px;
  color: var(--pink);
  font-size: 8px;
  letter-spacing: 0.12em;
}

.project-name {
  color: var(--fg-dim);
  font-size: 12px;
  font-weight: 650;
  text-decoration: none;
}

.project-name:hover {
  color: var(--accent);
  text-decoration: none;
}

.project-name span {
  color: var(--aqua);
  font-family: var(--mono);
}

.project-list p {
  margin: 3px 0 0;
  color: var(--faint);
  font-family: var(--mono);
  font-size: 9px;
  line-height: 1.6;
}

.channels-panel {
  padding-bottom: 13px;
}

.channel-link,
.system-state {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 0;
  border-top: 1px dashed var(--border);
  color: var(--fg-dim);
  font-size: 11px;
  text-decoration: none;
}

.channel-link:hover {
  color: var(--accent);
  text-decoration: none;
}

.channel-value {
  color: var(--faint);
  font-size: 9px;
}

.system-state {
  margin-top: 5px;
  color: var(--faint);
  font-size: 8px;
}

.system-state b {
  color: var(--aqua);
  font-weight: 500;
}

.closing {
  padding: 78px 24px 92px;
  border-top: 1px solid var(--border);
  text-align: center;
}

.closing-inner {
  max-width: 720px;
  margin: 0 auto;
}

.kicker {
  margin: 0 0 15px;
  color: var(--pink);
  font-family: var(--mono);
  font-size: 10px;
  letter-spacing: 0.22em;
}

.closing h2 {
  margin: 0 0 12px;
  color: var(--fg-strong);
  font-size: clamp(25px, 3.5vw, 39px);
  letter-spacing: -0.035em;
}

.closing-copy {
  margin: 0 0 27px;
  color: var(--muted);
  font-size: 14px;
}

.cta {
  display: flex;
  justify-content: center;
  flex-wrap: wrap;
  gap: 12px;
}

.btn {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 11px 20px;
  clip-path: polygon(var(--corner-cut-sm) 0, 100% 0, 100% calc(100% - var(--corner-cut-sm)), calc(100% - var(--corner-cut-sm)) 100%, 0 100%, 0 var(--corner-cut-sm));
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-decoration: none;
  transition: transform 0.2s, box-shadow 0.2s;
}

.btn:hover {
  transform: translateY(-2px);
  text-decoration: none;
}

.btn.solid {
  background: var(--accent);
  color: var(--accent-ink);
  box-shadow: 0 0 16px var(--accent-a32);
}

.btn.line {
  border: 1px solid var(--border-strong);
  color: var(--fg-dim);
  background: var(--ghost-bg);
}

.btn.line:hover {
  border-color: var(--aqua-a32);
  color: var(--aqua);
}

@media (max-width: 920px) {
  .home-layout {
    grid-template-columns: minmax(0, 1fr) 280px;
    gap: 22px;
  }
}

@media (max-width: 760px) {
  .home-layout {
    grid-template-columns: 1fr;
    padding: 64px 20px 72px;
  }

  .sidebar {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    align-items: start;
  }

  .profile-panel,
  .projects-panel {
    grid-column: 1 / -1;
  }
}

@media (max-width: 520px) {
  .sidebar {
    grid-template-columns: 1fr;
  }

  .profile-panel,
  .projects-panel {
    grid-column: auto;
  }

  .sec-head {
    align-items: start;
    flex-direction: column;
    gap: 12px;
  }

  .post {
    padding: 19px 17px;
  }

  .post h3 {
    padding-right: 0;
    font-size: 17px;
  }

  .post-meta {
    flex-wrap: wrap;
    gap: 8px;
    padding-right: 48px;
  }

  .badge {
    font-size: 8px;
  }

  .closing {
    padding: 64px 20px 72px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .post,
  .btn {
    transition: none;
  }
}
</style>
