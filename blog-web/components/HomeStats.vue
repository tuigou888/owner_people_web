<script setup lang="ts">
interface Item {
  label: string
  value: number
  unit: string
}

const props = defineProps<{ items: Item[] }>()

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
        <p class="label">{{ it.label }}</p>
      </div>
    </div>
  </section>
</template>

<style scoped>
.stats {
  background: #080a0f;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
  color: #eef1f6;
}

.stats-inner {
  max-width: 1180px;
  margin: 0 auto;
  padding: 44px 28px;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 24px;
}

.stat {
  position: relative;
  padding-left: 24px;
}

.stat + .stat::before {
  content: '';
  position: absolute;
  left: 0;
  top: 6px;
  bottom: 6px;
  width: 1px;
  background: linear-gradient(to bottom, transparent, rgba(255, 255, 255, 0.14), transparent);
}

.stat:first-child {
  padding-left: 0;
}

.value {
  margin: 0;
  display: flex;
  align-items: baseline;
  gap: 6px;
  font-family: ui-monospace, "JetBrains Mono", "SF Mono", Menlo, monospace;
}

.num {
  font-size: clamp(30px, 4vw, 46px);
  font-weight: 700;
  letter-spacing: -0.04em;
  color: #c6f24e;
  font-variant-numeric: tabular-nums;
}

.unit {
  font-size: 12px;
  color: #6d7484;
  letter-spacing: 0.1em;
}

.label {
  margin: 6px 0 0;
  font-size: 13px;
  color: #8b93a5;
  letter-spacing: 0.04em;
}

@media (max-width: 720px) {
  .stats-inner {
    grid-template-columns: 1fr;
    gap: 28px;
    padding: 32px 24px;
  }

  .stat {
    padding-left: 0;
  }

  .stat + .stat::before {
    display: none;
  }

  .stat + .stat {
    border-top: 1px solid rgba(255, 255, 255, 0.06);
    padding-top: 24px;
  }
}
</style>
