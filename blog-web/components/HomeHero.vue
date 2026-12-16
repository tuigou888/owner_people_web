<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref } from 'vue'

interface HistoryLine {
  id: number
  cmd: string
  out: string
}

const termLines = [
  { prompt: 'whoami', out: '贾晓宸 · AI 工程 / 安全研究' },
  { prompt: 'cat focus.md', out: 'LLM 应用工程 · 攻击面分析 · 量化策略' },
  { prompt: 'ls stack/', out: 'go  vue  python  postgres  redis  meilisearch' },
  { prompt: 'uptime', out: '持续构建中 — 研究与工程并线推进' },
]

const commandNames = [
  'help',
  'whoami',
  'cat',
  'ls',
  'pwd',
  'echo',
  'date',
  'uptime',
  'history',
  'clear',
  'stack',
  'skills',
  'posts',
  'sudo',
  'exit',
]

const completions: Record<string, string[]> = {
  cat: ['focus.md'],
  ls: ['stack/', 'focus.md'],
}

let lineId = 0

const commandHistory = ref<string[]>(termLines.map((l) => l.prompt))
const historyCursor = ref(commandHistory.value.length)
const historyLines = ref<HistoryLine[]>([])
const inputValue = ref('')
const typing = ref(false)
const inputEl = ref<HTMLInputElement | null>(null)
const bodyEl = ref<HTMLElement | null>(null)
let typingTimer: ReturnType<typeof setTimeout> | undefined

function runCommand(line: string): string {
  const [cmd, ...args] = line.split(/\s+/)

  switch (cmd) {
    case 'help':
      return [
        '可用命令: help  whoami  cat  ls  pwd  echo  date  uptime  history  clear',
        'Tab 补全命令或参数 · ↑/↓ 浏览历史 · Ctrl+L 清屏',
      ].join('\n')
    case 'whoami':
      return '贾晓宸 · AI 工程 / 安全研究'
    case 'cat': {
      if (!args[0]) return 'cat: 缺少文件名 (试试 cat focus.md)'
      if (args[0] === 'focus.md') return 'LLM 应用工程 · 攻击面分析 · 量化策略'
      return `cat: ${args[0]}: No such file or directory`
    }
    case 'ls': {
      if (!args[0]) return 'focus.md  stack/'
      if (args[0] === 'stack' || args[0] === 'stack/') {
        return 'go  vue  python  postgres  redis  meilisearch'
      }
      return `ls: ${args[0]}: No such file or directory`
    }
    case 'pwd':
      return '/home/guest'
    case 'echo':
      return args.join(' ')
    case 'date':
      return new Date().toLocaleString('zh-CN', { hour12: false, timeZone: 'Asia/Shanghai' })
    case 'uptime':
      return '持续构建中 — 研究与工程并线推进'
    case 'history':
      return commandHistory.value
        .map((c, i) => `${String(i + 1).padStart(3, ' ')}  ${c}`)
        .join('\n')
    case 'stack':
    case 'skills':
      return 'Go · Vue · Python · PostgreSQL · Redis · Meilisearch'
    case 'posts':
      return '文章档案: /posts · 内容检索: /search'
    case 'sudo':
      return 'sudo: 此终端不授予额外权限'
    case 'exit':
      return '会话保持中 — 欢迎继续探索'
    default:
      return `${cmd}: command not found (输入 help 查看可用命令)`
  }
}

function setInput(value: string) {
  inputValue.value = value
  if (inputEl.value) {
    inputEl.value.value = value
    inputEl.value.setSelectionRange(value.length, value.length)
  }
}

function markTyping() {
  typing.value = true
  clearTimeout(typingTimer)
  typingTimer = setTimeout(() => {
    typing.value = false
  }, 450)
}

function focusInput() {
  inputEl.value?.focus({ preventScroll: true })
}

async function scrollToBottom() {
  await nextTick()
  const el = bodyEl.value
  if (el) el.scrollTop = el.scrollHeight
}

function submit() {
  const line = inputValue.value.trim()
  setInput('')

  if (!line) {
    historyCursor.value = commandHistory.value.length
    return
  }

  if (commandHistory.value[commandHistory.value.length - 1] !== line) {
    commandHistory.value.push(line)
  }
  historyCursor.value = commandHistory.value.length

  if (line === 'clear') {
    historyLines.value = []
    scrollToBottom()
    return
  }

  historyLines.value.push({
    id: ++lineId,
    cmd: line,
    out: runCommand(line),
  })
  scrollToBottom()
}

function navigateHistory(dir: -1 | 1) {
  const list = commandHistory.value
  if (!list.length) return

  if (dir === -1) {
    if (historyCursor.value > 0) historyCursor.value -= 1
  } else if (historyCursor.value < list.length) {
    historyCursor.value += 1
  }

  const next = historyCursor.value >= list.length ? '' : list[historyCursor.value]
  setInput(next)
  markTyping()
}

function complete() {
  const raw = inputValue.value
  const trailingSpace = /\s$/.test(raw)
  const tokens = raw.trim().split(/\s+/).filter(Boolean)
  const hasSpace = /\s/.test(raw)

  let candidates: string[] = []
  let prefix = ''
  let before = ''

  if (!hasSpace) {
    prefix = raw
    candidates = commandNames.filter((c) => c.startsWith(prefix))
  } else {
    const cmd = tokens[0]
    prefix = trailingSpace ? '' : (tokens[tokens.length - 1] ?? '')
    candidates = (completions[cmd] ?? []).filter((c) => c.startsWith(prefix))
    before = trailingSpace ? raw : raw.slice(0, raw.length - prefix.length)
  }

  if (!candidates.length) return

  if (candidates.length === 1) {
    setInput(hasSpace ? `${before}${candidates[0]} ` : `${candidates[0]} `)
    return
  }

  let common = candidates[0]
  for (const c of candidates.slice(1)) {
    while (!c.startsWith(common)) common = common.slice(0, -1)
  }

  if (common.length > prefix.length) {
    setInput(hasSpace ? `${before}${common}` : common)
  }
}

function onInput(e: Event) {
  inputValue.value = (e.target as HTMLInputElement).value
  historyCursor.value = commandHistory.value.length
  markTyping()
}

function onKeydown(e: KeyboardEvent) {
  if (e.isComposing) return

  switch (e.key) {
    case 'Enter':
      e.preventDefault()
      submit()
      break
    case 'ArrowUp':
      e.preventDefault()
      navigateHistory(-1)
      break
    case 'ArrowDown':
      e.preventDefault()
      navigateHistory(1)
      break
    case 'Tab':
      e.preventDefault()
      complete()
      break
    case 'Escape':
      inputEl.value?.blur()
      break
    case 'c':
    case 'C':
      if (e.ctrlKey) {
        e.preventDefault()
        setInput('')
        typing.value = false
      }
      break
    case 'l':
    case 'L':
      if (e.ctrlKey) {
        e.preventDefault()
        historyLines.value = []
        scrollToBottom()
      }
      break
    case 'u':
    case 'U':
      if (e.ctrlKey) {
        e.preventDefault()
        setInput('')
      }
      break
  }
}

onBeforeUnmount(() => {
  clearTimeout(typingTimer)
})
</script>

<template>
  <section class="hero">
    <div class="hero-inner">
      <div class="copy">
        <p class="eyebrow" style="--d: 0ms">
          <i class="pulse" />
          SYSTEM ONLINE · AI ENGINEERING × SECURITY
        </p>

        <h1 class="title">
          <span class="l1 glitch" data-text="构建可验证的" style="--d: 90ms">构建可验证的</span>
          <span class="l2" style="--d: 180ms">智能与安全系统</span>
        </h1>

        <p class="lede" style="--d: 300ms">
          研究生在读。把大模型的工程落地、攻击面分析与量化策略，
          拆成能跑、能测、能复盘的系统 —— 然后写下来。
        </p>

        <div class="cta" style="--d: 400ms">
          <NuxtLink to="/posts" class="btn solid">
            进入数据流
            <span class="arrow">→</span>
          </NuxtLink>
          <NuxtLink to="/search" class="btn line">检索信号</NuxtLink>
        </div>

        <dl class="facts" style="--d: 500ms">
          <div>
            <dt>// 方向</dt>
            <dd>AI 工程 / 网络安全</dd>
          </div>
          <div>
            <dt>// 栈</dt>
            <dd>Go · Vue · Python</dd>
          </div>
          <div>
            <dt>// 状态</dt>
            <dd class="live">持续输出中</dd>
          </div>
        </dl>
      </div>

      <aside class="terminal" style="--d: 240ms">
        <div class="term-bar">
          <i /><i /><i />
          <span>guest@nightcity:~ — bash</span>
        </div>
        <div ref="bodyEl" class="term-body" @click="focusInput">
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
          <p
            v-for="l in historyLines"
            :key="l.id"
            class="term-line"
            :style="{ '--d': '0ms' }"
          >
            <span class="prompt">$</span>
            <span class="cmd">{{ l.cmd }}</span>
            <span class="out">{{ l.out }}</span>
          </p>
          <p class="term-line live-line" :style="{ '--d': '900ms' }">
            <span class="prompt">$</span>
            <span v-if="inputValue" class="cmd">{{ inputValue }}</span>
            <span class="caret" :class="{ typing }" />
            <input
              ref="inputEl"
              class="term-input"
              type="text"
              autocomplete="off"
              autocapitalize="off"
              autocorrect="off"
              spellcheck="false"
              aria-label="终端命令输入"
              :value="inputValue"
              @input="onInput"
              @keydown="onKeydown"
            />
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
  /* .orb 装饰按设计超出右缘 120px（响应式下 220px），hidden 仍会让 hero
     成为可横向滚动的容器：focus/scroll-into-view 类事件可把它滚走，
     导致标题被裁出视口。clip 完全禁止滚动；不支持的旧浏览器回退 hidden。 */
  overflow: clip;
  background: transparent;
  color: var(--fg);
  padding: 96px 0 120px;
  isolation: isolate;
}

/* 背景层已上移为全站统一背景（AppBackground），hero 保持透明以露出统一背景 */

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
  color: var(--muted);
  margin: 0 0 22px;
  animation: rise 0.8s cubic-bezier(0.2, 0.8, 0.2, 1) both;
  animation-delay: var(--d);
}

.pulse {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 0 0 var(--accent-a55);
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
  color: var(--fg-strong);
  position: relative;
  display: inline-block;
}

/* 故障艺术标题：青/品红残影错位，多数时间隐没，偶发撕裂。
   强度由 --glitch-soft 控制（浅色宣纸主题自动减弱） */
.glitch::before,
.glitch::after {
  content: attr(data-text);
  position: absolute;
  inset: 0;
  pointer-events: none;
  opacity: 0;
}

.glitch::before {
  color: var(--aqua);
  animation: glitch-a 3.2s infinite steps(2, jump-none);
}

.glitch::after {
  color: var(--pink);
  animation: glitch-b 2.7s infinite steps(2, jump-none);
}

@keyframes glitch-a {
  0%, 91%, 100% { opacity: 0; transform: none; clip-path: none; }
  92% { opacity: var(--glitch-soft); transform: translate(-3px, 2px); clip-path: inset(10% 0 60% 0); }
  95% { opacity: var(--glitch-soft); transform: translate(2px, -2px); clip-path: inset(50% 0 20% 0); }
}

@keyframes glitch-b {
  0%, 89%, 100% { opacity: 0; transform: none; clip-path: none; }
  90% { opacity: var(--glitch-soft); transform: translate(3px, -1px); clip-path: inset(30% 0 40% 0); }
  94% { opacity: var(--glitch-soft); transform: translate(-2px, 2px); clip-path: inset(70% 0 5% 0); }
}

/* 品红邻位幽灵字：数据流中未解码的一行 */
.lede {
  position: relative;
}

.lede::after {
  content: 'SIGNAL_DECODED: 0x2F';
  position: absolute;
  right: 0;
  top: -20px;
  font-family: var(--mono);
  font-size: 10px;
  letter-spacing: 0.18em;
  color: var(--pink);
  opacity: 0.55;
}

.l2 {
  color: transparent;
  -webkit-text-stroke: 1.4px var(--heading-stroke);
  text-stroke: 1.4px var(--heading-stroke);
}

.lede {
  max-width: 46ch;
  font-size: 16px;
  line-height: 1.85;
  color: var(--fg-dim);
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
  background: var(--accent);
  color: var(--accent-ink);
  box-shadow: 0 10px 30px -10px var(--accent-a70);
}

.btn.solid:hover {
  box-shadow: 0 16px 40px -12px var(--accent-a95);
}

.btn .arrow {
  transition: transform 0.25s;
}

.btn.solid:hover .arrow {
  transform: translateX(4px);
}

.btn.line {
  color: var(--ghost-fg);
  border: 1px solid var(--ghost-border);
  background: var(--ghost-bg);
}

.btn.line:hover {
  border-color: var(--accent-a60);
  background: var(--accent-a08);
}

.facts {
  display: flex;
  flex-wrap: wrap;
  gap: 40px;
  margin: 0;
  padding-top: 26px;
  border-top: 1px solid var(--border);
  animation: rise 0.9s cubic-bezier(0.2, 0.8, 0.2, 1) both;
  animation-delay: var(--d);
}

.facts dt {
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 10.5px;
  letter-spacing: 0.16em;
  color: var(--faint);
  margin-bottom: 6px;
}

.facts dd {
  margin: 0;
  font-size: 14px;
  color: var(--fg-dim);
}

.facts .live {
  color: var(--accent);
}

/* ---------- 终端卡：切角霓虹面板 ---------- */
.terminal {
  position: relative;
  z-index: 3;
  border: 1px solid var(--glass-border);
  border-radius: 0;
  clip-path: polygon(
    var(--corner-cut) 0,
    100% 0,
    100% calc(100% - var(--corner-cut)),
    calc(100% - var(--corner-cut)) 100%,
    0 100%,
    0 var(--corner-cut)
  );
  background: var(--glass-bg);
  backdrop-filter: blur(14px);
  box-shadow: var(--shadow-strong), inset 0 1px 0 var(--glass-highlight);
  overflow: hidden;
  transition: border-color 0.3s, box-shadow 0.3s;
  animation: rise 1s cubic-bezier(0.2, 0.8, 0.2, 1) both;
  animation-delay: var(--d);
}

.terminal:focus-within {
  border-color: var(--accent-a60);
  box-shadow: var(--shadow-strong), 0 0 28px -8px var(--accent-a55), inset 0 1px 0 var(--glass-highlight);
}

.term-bar {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
  background: var(--glass-bar);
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
  color: var(--faint);
}

.term-body {
  position: relative;
  padding: 20px 20px 26px;
  font-family: ui-monospace, "JetBrains Mono", "SF Mono", Menlo, Consolas, monospace;
  font-size: 12.5px;
  line-height: 1.9;
  max-height: 340px;
  overflow-y: auto;
  scrollbar-width: thin;
  scrollbar-color: var(--accent-a25) transparent;
}

.term-body::-webkit-scrollbar {
  width: 6px;
}

.term-body::-webkit-scrollbar-thumb {
  background: var(--accent-a25);
  border-radius: 3px;
}

.term-line {
  margin: 0 0 10px;
  opacity: 0;
  transform: translateY(6px);
  animation: line-in 0.5s ease-out both;
  animation-delay: var(--d);
}

.term-line .prompt {
  color: var(--pink);
  margin-right: 8px;
}

.term-line .cmd {
  color: var(--fg);
  text-shadow: 0 0 10px var(--accent-a25);
}

.term-line .out {
  display: block;
  color: var(--terminal-out);
  padding-left: 18px;
  border-left: 1px solid var(--accent-a25);
  margin-top: 4px;
  white-space: pre-wrap;
}

.caret {
  display: inline-block;
  width: 7px;
  height: 14px;
  background: var(--accent);
  box-shadow: 0 0 10px var(--accent-a55);
  vertical-align: -2px;
  animation: blink 1.1s steps(2, start) infinite;
}

.caret.typing {
  animation: none;
  opacity: 1;
  box-shadow: 0 0 14px var(--accent);
}

.live-line .cmd {
  text-shadow: 0 0 10px var(--accent-a25);
}

.term-input {
  position: absolute;
  left: 0;
  top: 0;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: 0;
  border: 0;
  opacity: 0;
  pointer-events: none;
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
  border: 1px solid var(--accent-a16);
}

.r1 {
  inset: 12%;
  border-style: dashed;
  animation: spin 34s linear infinite;
}

.r2 {
  inset: 26%;
  border-color: var(--aqua-a20);
  animation: spin 22s linear infinite reverse;
}

.r3 {
  inset: 40%;
  border-color: var(--orb-ring-dim);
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
  background: radial-gradient(circle, var(--accent-a50), transparent 68%);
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
  color: var(--faint);
}

.scroll-hint span {
  width: 1px;
  height: 32px;
  background: linear-gradient(to bottom, transparent, var(--accent));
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
    box-shadow: 0 0 0 0 var(--accent-a55);
  }
  70% {
    box-shadow: 0 0 0 12px transparent;
  }
  100% {
    box-shadow: 0 0 0 0 transparent;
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

  .lede::after {
    display: none;
  }
}

@media (prefers-reduced-motion: reduce) {
  .orb,
  .scroll-hint span {
    animation: none !important;
  }

  .glitch::before,
  .glitch::after {
    animation: none !important;
    opacity: 0;
  }
}
</style>
