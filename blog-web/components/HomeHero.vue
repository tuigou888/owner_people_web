<script setup lang="ts">
const termLines = [
  { prompt: 'whoami', out: '贾晓宸 · AI 工程 / 安全研究' },
  { prompt: 'cat focus.md', out: 'LLM 应用工程 · 攻击面分析 · 量化策略' },
  { prompt: 'ls stack/', out: 'go  vue  python  postgres  redis  meilisearch' },
  { prompt: 'uptime', out: '持续构建中 — 研究与工程并线推进' },
]
</script>

<template>
  <section class="hero">
    <div class="hero-bg" aria-hidden="true">
      <span class="blob blob-a" />
      <span class="blob blob-b" />
      <span class="grid" />
      <span class="vignette" />
    </div>

    <HomeParticles />

    <div class="hero-inner">
      <div class="copy">
        <p class="eyebrow" style="--d: 0ms">
          <i class="pulse" />
          SYSTEM ONLINE · AI ENGINEERING × SECURITY
        </p>

        <h1 class="title">
          <span class="l1" style="--d: 90ms">构建可验证的</span>
          <span class="l2" style="--d: 180ms">智能与安全系统</span>
        </h1>

        <p class="lede" style="--d: 300ms">
          研究生在读。把大模型的工程落地、攻击面分析与量化策略，
          拆成能跑、能测、能复盘的系统 —— 然后写下来。
        </p>

        <div class="cta" style="--d: 400ms">
          <NuxtLink to="/posts" class="btn solid">
            进入文章档案
            <span class="arrow">→</span>
          </NuxtLink>
          <NuxtLink to="/search" class="btn line">检索内容</NuxtLink>
        </div>

        <dl class="facts" style="--d: 500ms">
          <div>
            <dt>方向</dt>
            <dd>AI 工程 / 网络安全</dd>
          </div>
          <div>
            <dt>栈</dt>
            <dd>Go · Vue · Python</dd>
          </div>
          <div>
            <dt>状态</dt>
            <dd class="live">持续输出中</dd>
          </div>
        </dl>
      </div>

      <aside class="terminal" style="--d: 240ms">
        <div class="term-bar">
          <i /><i /><i />
          <span>whoami — bash</span>
        </div>
        <div class="term-body">
          <p
            v-for="(l, i) in termLines"
            :key="l.prompt"
            class="term-line"
            :style="{ '--d': `${300 + i * 130}ms` }"
          >
            <span class="prompt">$</span>
            <span class="cmd">{{ l.prompt }}</span>
            <span class="out">{{ l.out }}</span>
          </p>
          <p class="term-line live-line" :style="{ '--d': '900ms' }">
            <span class="prompt">$</span>
            <span class="caret" />
          </p>
        </div>
      </aside>
    </div>

    <div class="orb" aria-hidden="true">
      <span class="ring r1" />
      <span class="ring r2" />
      <span class="ring r3" />
      <span class="core" />
    </div>

    <div class="scroll-hint" aria-hidden="true">
      <span />
      SCROLL
    </div>
  </section>
</template>

<style scoped>
.hero {
  position: relative;
  overflow: hidden;
  background: #05060a;
  color: #eef1f6;
  padding: 96px 0 120px;
  isolation: isolate;
}

/* ---------- 背景层 ---------- */
.hero-bg {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
}

.blob {
  position: absolute;
  border-radius: 50%;
  filter: blur(90px);
  opacity: 0.5;
}

.blob-a {
  width: 620px;
  height: 620px;
  left: -12%;
  top: -22%;
  background: radial-gradient(circle, rgba(198, 242, 78, 0.42), transparent 62%);
  animation: drift-a 26s ease-in-out infinite alternate;
}

.blob-b {
  width: 560px;
  height: 560px;
  right: -10%;
  bottom: -24%;
  background: radial-gradient(circle, rgba(79, 240, 208, 0.34), transparent 64%);
  animation: drift-b 34s ease-in-out infinite alternate;
}

.grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.045) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.045) 1px, transparent 1px);
  background-size: 64px 64px;
  mask-image: radial-gradient(ellipse 90% 70% at 50% 42%, #000 30%, transparent 78%);
}

.vignette {
  position: absolute;
  inset: 0;
  background: radial-gradient(ellipse at 50% 30%, transparent 40%, rgba(5, 6, 10, 0.92) 100%);
}

/* ---------- 内容 ---------- */
.hero-inner {
  position: relative;
  z-index: 2;
  max-width: 1180px;
  margin: 0 auto;
  padding: 0 28px;
  display: grid;
  grid-template-columns: 1.12fr 0.88fr;
  gap: 64px;
  align-items: center;
}

.eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  font-family: ui-monospace, "JetBrains Mono", "SF Mono", Menlo, Consolas, monospace;
  font-size: 11.5px;
  letter-spacing: 0.2em;
  color: #8b93a5;
  margin: 0 0 22px;
  animation: rise 0.8s cubic-bezier(0.2, 0.8, 0.2, 1) both;
  animation-delay: var(--d);
}

.pulse {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #c6f24e;
  box-shadow: 0 0 0 0 rgba(198, 242, 78, 0.55);
  animation: pulse 2.1s ease-out infinite;
}

.title {
  margin: 0 0 26px;
  font-size: clamp(40px, 5.4vw, 74px);
  line-height: 1.02;
  letter-spacing: -0.035em;
  font-weight: 900;
}

.title span {
  display: block;
  animation: rise 0.9s cubic-bezier(0.2, 0.8, 0.2, 1) both;
  animation-delay: var(--d);
}

.l1 {
  color: #f4f6fa;
}

.l2 {
  color: transparent;
  -webkit-text-stroke: 1.4px rgba(198, 242, 78, 0.85);
  text-stroke: 1.4px rgba(198, 242, 78, 0.85);
}

.lede {
  max-width: 46ch;
  font-size: 16px;
  line-height: 1.85;
  color: #9aa2b4;
  margin: 0 0 34px;
  animation: rise 0.9s cubic-bezier(0.2, 0.8, 0.2, 1) both;
  animation-delay: var(--d);
}

.cta {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  margin-bottom: 46px;
  animation: rise 0.9s cubic-bezier(0.2, 0.8, 0.2, 1) both;
  animation-delay: var(--d);
}

.btn {
  display: inline-flex;
  align-items: center;
  gap: 10px;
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

.btn.solid:hover {
  box-shadow: 0 16px 40px -12px rgba(198, 242, 78, 0.95);
}

.btn .arrow {
  transition: transform 0.25s;
}

.btn.solid:hover .arrow {
  transform: translateX(4px);
}

.btn.line {
  color: #e6ebf3;
  border: 1px solid rgba(255, 255, 255, 0.18);
  background: rgba(255, 255, 255, 0.03);
}

.btn.line:hover {
  border-color: rgba(198, 242, 78, 0.6);
  background: rgba(198, 242, 78, 0.08);
}

.facts {
  display: flex;
  flex-wrap: wrap;
  gap: 40px;
  margin: 0;
  padding-top: 26px;
  border-top: 1px solid rgba(255, 255, 255, 0.08);
  animation: rise 0.9s cubic-bezier(0.2, 0.8, 0.2, 1) both;
  animation-delay: var(--d);
}

.facts dt {
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 10.5px;
  letter-spacing: 0.16em;
  color: #6d7484;
  margin-bottom: 6px;
}

.facts dd {
  margin: 0;
  font-size: 14px;
  color: #d3d9e4;
}

.facts .live {
  color: #c6f24e;
}

/* ---------- 终端卡 ---------- */
.terminal {
  position: relative;
  z-index: 3;
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 14px;
  background: rgba(9, 11, 16, 0.78);
  backdrop-filter: blur(14px);
  box-shadow: 0 40px 90px -40px rgba(0, 0, 0, 0.95), inset 0 1px 0 rgba(255, 255, 255, 0.05);
  overflow: hidden;
  animation: rise 1s cubic-bezier(0.2, 0.8, 0.2, 1) both;
  animation-delay: var(--d);
}

.term-bar {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 12px 16px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.07);
  background: rgba(255, 255, 255, 0.02);
}

.term-bar i {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: #3a3f4b;
}

.term-bar i:first-child {
  background: #ff5f57;
}

.term-bar i:nth-child(2) {
  background: #febc2e;
}

.term-bar i:nth-child(3) {
  background: #28c840;
}

.term-bar span {
  margin-left: auto;
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 11px;
  color: #6d7484;
}

.term-body {
  padding: 20px 20px 26px;
  font-family: ui-monospace, "JetBrains Mono", "SF Mono", Menlo, Consolas, monospace;
  font-size: 12.5px;
  line-height: 1.9;
}

.term-line {
  margin: 0 0 10px;
  opacity: 0;
  transform: translateY(6px);
  animation: line-in 0.5s ease-out both;
  animation-delay: var(--d);
}

.term-line .prompt {
  color: #c6f24e;
  margin-right: 8px;
}

.term-line .cmd {
  color: #e6ebf3;
}

.term-line .out {
  display: block;
  color: #7f879a;
  padding-left: 18px;
  border-left: 1px solid rgba(198, 242, 78, 0.25);
  margin-top: 4px;
}

.caret {
  display: inline-block;
  width: 7px;
  height: 14px;
  background: #c6f24e;
  vertical-align: -2px;
  animation: blink 1.1s steps(2, start) infinite;
}

/* ---------- 装饰轨道 ---------- */
.orb {
  position: absolute;
  z-index: 1;
  right: -120px;
  top: 8%;
  width: 560px;
  height: 560px;
  pointer-events: none;
  opacity: 0.5;
}

.ring {
  position: absolute;
  inset: 0;
  border-radius: 50%;
  border: 1px solid rgba(198, 242, 78, 0.16);
}

.r1 {
  inset: 12%;
  border-style: dashed;
  animation: spin 34s linear infinite;
}

.r2 {
  inset: 26%;
  border-color: rgba(79, 240, 208, 0.2);
  animation: spin 22s linear infinite reverse;
}

.r3 {
  inset: 40%;
  border-color: rgba(255, 255, 255, 0.12);
  animation: spin 46s linear infinite;
}

.core {
  position: absolute;
  left: 50%;
  top: 50%;
  width: 110px;
  height: 110px;
  margin: -55px 0 0 -55px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(198, 242, 78, 0.5), transparent 68%);
  filter: blur(12px);
  animation: breathe 7s ease-in-out infinite;
}

.scroll-hint {
  position: absolute;
  left: 50%;
  bottom: 26px;
  transform: translateX(-50%);
  z-index: 2;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 10px;
  letter-spacing: 0.24em;
  color: #5f6675;
}

.scroll-hint span {
  width: 1px;
  height: 32px;
  background: linear-gradient(to bottom, transparent, #c6f24e);
  animation: slide 2.2s ease-in-out infinite;
}

/* ---------- 动效 ---------- */
@keyframes rise {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
  to {
    opacity: 1;
    transform: none;
  }
}

@keyframes line-in {
  to {
    opacity: 1;
    transform: none;
  }
}

@keyframes pulse {
  0% {
    box-shadow: 0 0 0 0 rgba(198, 242, 78, 0.55);
  }
  70% {
    box-shadow: 0 0 0 12px rgba(198, 242, 78, 0);
  }
  100% {
    box-shadow: 0 0 0 0 rgba(198, 242, 78, 0);
  }
}

@keyframes blink {
  0%, 49% {
    opacity: 1;
  }
  50%, 100% {
    opacity: 0;
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@keyframes breathe {
  0%, 100% {
    transform: scale(1);
    opacity: 0.7;
  }
  50% {
    transform: scale(1.18);
    opacity: 1;
  }
}

@keyframes drift-a {
  to {
    transform: translate3d(60px, 40px, 0) scale(1.12);
  }
}

@keyframes drift-b {
  to {
    transform: translate3d(-50px, -30px, 0) scale(1.08);
  }
}

@keyframes slide {
  0%, 100% {
    opacity: 0.2;
  }
  50% {
    opacity: 1;
  }
}

/* ---------- 响应式 / 降级 ---------- */
@media (max-width: 980px) {
  .hero-inner {
    grid-template-columns: 1fr;
    gap: 48px;
  }

  .orb {
    right: -220px;
    top: auto;
    bottom: -180px;
    opacity: 0.45;
  }

  .hero {
    padding: 72px 0 96px;
  }

  .facts {
    gap: 26px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hero *,
  .hero *::before,
  .hero *::after {
    animation: none !important;
    opacity: 1 !important;
    transform: none !important;
  }
}
</style>
