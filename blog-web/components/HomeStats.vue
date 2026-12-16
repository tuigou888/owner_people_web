<script setup lang="ts">
interface Item {
  label: string
  value: number
  unit: string
}

const props = defineProps<{ items: Item[] }>()

// 数据条英文系统标签（LABEL_MAP 中没有的回落为原中文标签）
const labelEn: Record<string, string> = {
  已发布文章: 'POSTS',
  累计阅读: 'VIEWS',
  内容领域: 'TAGS',
}

// SSR 先渲染真实值，进入视口后再从 0 滚到目标值，避免布局跳动
const shown = ref(props.items.map((i) => i.value))
const root = ref<HTMLElement | null>(null)

onMounted(() => {
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (reduce || !('IntersectionObserver' in window)) return

  const io = new IntersectionObserver(
    (entries) => {
      if (!entries[0].isIntersecting) return
      io.disconnect()
      run()
    },
    { threshold: 0.35 },
  )
  if (root.value) io.observe(root.value)
  else run()
})

function run() {
  const targets = props.items.map((i) => i.value)
  const duration = 1100
  const start = performance.now()
  shown.value = targets.map(() => 0)

  const tick = (now: number) => {
    const p = Math.min(1, (now - start) / duration)
    const eased = 1 - Math.pow(1 - p, 3)
    shown.value = targets.map((v) => Math.round(v * eased))
    if (p < 1) requestAnimationFrame(tick)
  }
  requestAnimationFrame(tick)
}
</script>

<template>
  <section ref="root" class="stats">
    <div class="stats-inner">
      <div v-for="(it, i) in items" :key="it.label" class="stat">
        <p class="value">
          <span class="num">{{ shown[i].toLocaleString('zh-CN') }}</span>
          <span class="unit">{{ it.unit }}</span>
        </p>
        <p class="label">
          <span class="zh">{{ it.label }}</span>
          <span class="en">{{ labelEn[it.label] ?? it.label }}</span>
        </p>
      </div>
    </div>
  </section>
</template>

<style scoped>
/* 数据条：1px 网格拼接的读数面板（参考 NEON://GHOST stats 条） */
/* 背景保持透明露出全站统一背景（与 hero/feed/closing 同节奏）；
   网格出血色只放在 1180px 的 .stats-inner 上：原先放在全宽 .stats 上，
   宽屏容器两侧会露出约 370px 的 --border 灰底色块 */
.stats {
  background: transparent;
  border-top: 1px solid var(--border);
  border-bottom: 1px solid var(--border);
  color: var(--fg);
}

.stats-inner {
  max-width: 1180px;
  margin: 0 auto;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 1px;
  background: var(--border);
}

.stat {
  position: relative;
  background: var(--bg-elev);
  padding: 26px 24px 22px;
  text-align: center;
  transition: background 0.3s;
}

.stat:hover {
  background: var(--accent-a04);
}

.stat::after {
  content: '//';
  position: absolute;
  right: 12px;
  top: 10px;
  font-family: var(--mono);
  font-size: 10px;
  color: var(--faint);
  opacity: 0.6;
}

.value {
  margin: 0;
  display: flex;
  align-items: baseline;
  justify-content: center;
  gap: 6px;
  font-family: var(--mono);
}

.num {
  font-size: clamp(28px, 3.6vw, 42px);
  font-weight: 700;
  letter-spacing: -0.02em;
  color: var(--accent);
  text-shadow: 0 0 14px var(--accent-a50);
  font-variant-numeric: tabular-nums;
}

.unit {
  font-size: 12px;
  color: var(--faint);
  letter-spacing: 0.1em;
}

.label {
  margin: 8px 0 0;
  display: flex;
  align-items: baseline;
  justify-content: center;
  gap: 10px;
}

.label .zh {
  font-size: 13px;
  color: var(--muted);
  letter-spacing: 0.06em;
}

.label .en {
  font-family: var(--mono);
  font-size: 10px;
  color: var(--faint);
  letter-spacing: 0.22em;
}

@media (max-width: 720px) {
  .stats-inner {
    grid-template-columns: 1fr;
    /* 单列时用下方显式分隔线，gap 归零避免与出血色叠成 2px 粗线 */
    gap: 0;
  }

  .stat + .stat {
    border-top: 1px solid var(--border);
  }
}
</style>
