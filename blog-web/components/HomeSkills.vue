<script setup lang="ts">
const skills = [  {
    index: '01',
    title: 'AI 工程',
    desc: '大模型应用落地：提示工程、检索增强、数据流水线，把模型能力封装成稳定服务。',
    tags: ['LLM 应用', 'RAG', '数据流水线', 'Python / Go'],
  },
  {
    index: '02',
    title: '网络安全',
    desc: 'Web 攻防与比赛实战：漏洞复现、加固脚本、流量回放，习惯从攻击者视角反推防御。',
    tags: ['CTF / AWD', 'Web 安全', '流量分析', '加固脚本'],
  },
  {
    index: '03',
    title: '算法研究',
    desc: '量化策略与启发式优化：形态识别、回测框架、群智能算法改进与实验验证。',
    tags: ['量化回测', '形态识别', 'BWO 优化', '论文复现'],
  },
  {
    index: '04',
    title: '全栈交付',
    desc: '从数据到界面完整交付：接口设计、缓存与搜索、容器编排与长期运维。',
    tags: ['Go / Gin', 'Vue / Nuxt', 'PostgreSQL', 'Docker'],
  },
]

// 光标跟随的高光位置，纯装饰；不改变任何布局
function track(e: MouseEvent) {
  const el = e.currentTarget as HTMLElement
  const r = el.getBoundingClientRect()
  el.style.setProperty('--mx', `${e.clientX - r.left}px`)
  el.style.setProperty('--my', `${e.clientY - r.top}px`)
}
</script>

<template>
  <section class="skills">
    <div class="wrap">
      <header class="sec-head">
        <p class="sec-label"><span>02</span> CAPABILITY</p>
        <h2 class="sec-title">四条能力线</h2>
        <p class="sec-desc">不是罗列技能点，而是我正在持续投入、并能交付产出的方向。</p>
      </header>

      <div class="grid">
        <article
          v-for="(s, i) in skills"
          :key="s.index"
          v-reveal
          class="card"
          :style="{ transitionDelay: `${i * 70}ms` }"
          @mousemove="track"
        >
          <span class="idx">{{ s.index }}</span>
          <h3>{{ s.title }}</h3>
          <p class="desc">{{ s.desc }}</p>
          <ul class="tags">
            <li v-for="t in s.tags" :key="t">{{ t }}</li>
          </ul>
        </article>
      </div>
    </div>
  </section>
</template>

<style scoped>
.skills {
  background: #05060a;
  color: #eef1f6;
  padding: 104px 0;
}

.wrap {
  max-width: 1180px;
  margin: 0 auto;
  padding: 0 28px;
}

.sec-head {
  max-width: 640px;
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
  color: #6d7484;
}

.sec-label span {
  color: #c6f24e;
}

.sec-title {
  margin: 0 0 14px;
  font-size: clamp(26px, 3.4vw, 40px);
  font-weight: 800;
  letter-spacing: -0.03em;
}

.sec-desc {
  margin: 0;
  color: #8b93a5;
  font-size: 15px;
  line-height: 1.8;
}

.grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 18px;
}

.card {
  position: relative;
  padding: 30px 30px 26px;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 16px;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.035), rgba(255, 255, 255, 0.01));
  overflow: hidden;
  transition: transform 0.4s cubic-bezier(0.2, 0.8, 0.2, 1), border-color 0.4s, box-shadow 0.4s;
}

.card::after {
  content: '';
  position: absolute;
  inset: 0;
  background: radial-gradient(420px circle at var(--mx, 50%) var(--my, 0%), rgba(198, 242, 78, 0.1), transparent 65%);
  opacity: 0;
  transition: opacity 0.35s;
  pointer-events: none;
}

.card:hover {
  transform: translateY(-5px);
  border-color: rgba(198, 242, 78, 0.32);
  box-shadow: 0 24px 60px -28px rgba(198, 242, 78, 0.45);
}

.card:hover::after {
  opacity: 1;
}

.idx {
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 12px;
  color: #4d5361;
  letter-spacing: 0.12em;
  transition: color 0.3s;
}

.card:hover .idx {
  color: #c6f24e;
}

.card h3 {
  margin: 14px 0 12px;
  font-size: 21px;
  font-weight: 700;
  letter-spacing: -0.01em;
}

.desc {
  margin: 0 0 20px;
  color: #8b93a5;
  font-size: 14px;
  line-height: 1.85;
}

.tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.tags li {
  padding: 4px 10px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 6px;
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 11px;
  color: #98a0b1;
}

@media (max-width: 820px) {
  .skills {
    padding: 72px 0;
  }

  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
