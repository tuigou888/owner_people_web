<script setup lang="ts">
// 全部来自本机真实项目目录，不编造指标
const projects = [
  {
    index: '01',
    name: '公考 AI 分析平台',
    kicker: 'Go · 数据采集 · 岗位匹配 · LLM 解读',
    desc: '抓取并结构化历年职位与报考数据，做岗位竞争度分析，再由大模型生成可读的选岗建议。',
    tags: ['Go', '数据清洗', 'LLM 应用'],
    span: 'wide',
  },
  {
    index: '02',
    name: '缠论量化引擎',
    kicker: 'Python · 笔段划分 · 回测 · 选股',
    desc: '把缠论的笔、线段、中枢规则代码化，输出可回测的信号序列。',
    tags: ['量化', '形态识别'],
    span: 'narrow',
  },
  {
    index: '03',
    name: 'bittrend 行情面板',
    kicker: 'Vue · 实时行情 · 趋势可视化',
    desc: '前后端分离的行情趋势面板，聚合多周期数据做趋势对照。',
    tags: ['Vue', '可视化'],
    span: 'narrow',
  },
  {
    index: '04',
    name: '仓储管理系统',
    kicker: '全栈 · 入库出库 · 库存盘点',
    desc: '覆盖入库、出库、盘点与库存预警的完整业务闭环，权限与操作留痕齐全。',
    tags: ['业务系统', '权限'],
    span: 'wide',
  },
]
</script>

<template>
  <section class="projects">
    <div class="wrap">
      <header class="sec-head">
        <p class="sec-label"><span>▮</span> <span class="no">03</span> SELECTED WORK</p>
        <h2 class="sec-title">在做的系统</h2>
        <p class="sec-desc">挑四个有代表性的：一个用模型做决策，一个用规则抓形态，一个解决数据呈现，一个跑通业务闭环。</p>
      </header>

      <div class="grid">
        <article
          v-for="(p, i) in projects"
          :key="p.index"
          v-reveal
          class="card"
          :class="p.span"
          :style="{ transitionDelay: `${i * 60}ms` }"
        >
          <div class="head">
            <span class="idx">{{ p.index }}</span>
            <ul class="tags">
              <li v-for="t in p.tags" :key="t">{{ t }}</li>
            </ul>
          </div>
          <h3>{{ p.name }}</h3>
          <p class="kicker">{{ p.kicker }}</p>
          <p class="desc">{{ p.desc }}</p>
          <span class="sheen" aria-hidden="true" />
        </article>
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
