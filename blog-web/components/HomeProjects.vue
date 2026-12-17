<script setup lang="ts">
// 内容来自站点设置（管理端「首页内容」可配置），读取失败时使用内置默认值
const { projects, projectsTitle, projectsDesc } = useHomeShowcase()
</script>

<template>
  <section class="projects">
    <div class="wrap">
      <header class="sec-head">
        <p class="sec-label"><span>▮</span> <span class="no">03</span> SELECTED WORK</p>
        <h2 class="sec-title">{{ projectsTitle }}</h2>
        <p class="sec-desc">{{ projectsDesc }}</p>
      </header>

      <div class="grid">
        <component
          :is="p.github ? 'a' : 'article'"
          v-for="(p, i) in projects"
          :key="i"
          v-reveal
          class="card"
          :class="[p.span, { linkable: !!p.github }]"
          :style="{ transitionDelay: `${i * 60}ms` }"
          :href="p.github || undefined"
          :target="p.github ? '_blank' : undefined"
          :rel="p.github ? 'noopener noreferrer' : undefined"
          :title="p.github ? `打开 ${p.name} 的 GitHub 仓库` : undefined"
        >
          <div class="head">
            <span class="idx">{{ String(i + 1).padStart(2, '0') }}</span>
            <ul class="tags">
              <li v-for="t in p.tags" :key="t">{{ t }}</li>
            </ul>
          </div>
          <h3>{{ p.name }}</h3>
          <p class="kicker">{{ p.kicker }}</p>
          <p class="desc">{{ p.desc }}</p>
          <span v-if="p.github" class="repo-link">
            <svg viewBox="0 0 16 16" width="14" height="14" fill="currentColor" aria-hidden="true">
              <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8Z" />
            </svg>
            GitHub 仓库 →
          </span>
          <span class="sheen" aria-hidden="true" />
        </component>
      </div>
    </div>
  </section>
</template>

<style scoped>
.projects {
  background: transparent;
  color: var(--fg);
  padding: 104px 0;
  border-top: 1px solid var(--border);
}

.wrap {
  max-width: 1180px;
  margin: 0 auto;
  padding: 0 28px;
}

.sec-head {
  max-width: 660px;
  margin-bottom: 48px;
}

.sec-label {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 0 0 16px;
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 11px;
  letter-spacing: 0.22em;
  color: var(--faint);
}

.sec-label span {
  color: var(--pink);
}

.sec-label .no {
  color: var(--aqua);
}

.sec-title {
  margin: 0 0 14px;
  font-size: clamp(26px, 3.4vw, 40px);
  font-weight: 800;
  letter-spacing: -0.03em;
}

.sec-desc {
  margin: 0;
  color: var(--muted);
  font-size: 15px;
  line-height: 1.8;
}

.grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 18px;
}

/* 切角霓虹面板，与能力卡同族 */
.card {
  position: relative;
  display: flex;
  flex-direction: column;
  padding: 28px;
  border: 1px solid var(--border);
  border-radius: 0;
  clip-path: polygon(
    var(--corner-cut) 0,
    100% 0,
    100% calc(100% - var(--corner-cut)),
    calc(100% - var(--corner-cut)) 100%,
    0 100%,
    0 var(--corner-cut)
  );
  background: var(--card-grad);
  overflow: hidden;
  transition: transform 0.4s cubic-bezier(0.2, 0.8, 0.2, 1), border-color 0.4s, box-shadow 0.4s;
}

.card.wide {
  grid-column: span 2;
}

.card.narrow {
  grid-column: span 1;
}

.card:hover {
  transform: translateX(4px);
  border-color: var(--aqua-a32);
  box-shadow:
    0 0 24px var(--aqua-a12),
    inset 0 0 24px var(--aqua-a12);
}

/* 配置了 GitHub 链接的卡片：整卡可点击跳转仓库 */
.card.linkable {
  cursor: pointer;
  color: inherit;
  text-decoration: none;
}

.card.linkable:hover {
  color: inherit;
  text-decoration: none;
}

.card.linkable:hover h3 {
  color: var(--accent);
}

.repo-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 16px;
  font-family: var(--mono);
  font-size: 11.5px;
  letter-spacing: 0.04em;
  color: var(--aqua);
  transition: color 0.2s;
}

.card.linkable:hover .repo-link {
  color: var(--accent);
}

.sheen {
  position: absolute;
  inset: auto 0 0 0;
  height: 0;
  background: linear-gradient(to top, var(--aqua-a12), transparent);
  transition: height 0.45s cubic-bezier(0.2, 0.8, 0.2, 1);
  pointer-events: none;
}

.card:hover .sheen {
  height: 62%;
}

.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 22px;
}

.idx {
  font-family: var(--mono);
  font-size: 12px;
  color: var(--pink);
  letter-spacing: 0.12em;
}

.tags {
  display: flex;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.tags li {
  padding: 3px 9px;
  border-radius: 0;
  border: 1px solid var(--border);
  background: var(--chip-bg);
  font-family: var(--mono);
  font-size: 10.5px;
  color: var(--muted);
}

.card h3 {
  margin: 0 0 8px;
  font-size: clamp(18px, 2vw, 23px);
  font-weight: 700;
  letter-spacing: -0.01em;
}

.kicker {
  margin: 0 0 14px;
  font-family: var(--mono);
  font-size: 11.5px;
  letter-spacing: 0.04em;
  color: var(--aqua);
}

.kicker::before {
  content: '> ';
  color: var(--pink);
}

.desc {
  margin: 0;
  color: var(--muted);
  font-size: 13.5px;
  line-height: 1.85;
}

@media (max-width: 900px) {
  .projects {
    padding: 72px 0;
  }

  .grid {
    grid-template-columns: 1fr;
  }

  .card.wide,
  .card.narrow {
    grid-column: span 1;
  }
}
</style>
