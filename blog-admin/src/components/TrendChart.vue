<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    points: { day: string; pv: number }[]
    height?: number
  }>(),
  { height: 240 },
)

// 画布坐标系（SVG viewBox），随容器宽度等比缩放
const W = 720
const H = 240
const PAD = { top: 18, right: 16, bottom: 30, left: 40 }

const max = computed(() => Math.max(1, ...props.points.map((p) => p.pv)))

// 将数据点映射到画布坐标
const coords = computed(() => {
  const n = props.points.length
  const innerW = W - PAD.left - PAD.right
  const innerH = H - PAD.top - PAD.bottom
  return props.points.map((p, i) => {
    const x = PAD.left + (n === 1 ? innerW / 2 : (innerW * i) / (n - 1))
    const y = PAD.top + innerH - (p.pv / max.value) * innerH
    return { x, y, ...p }
  })
})

// 折线路径
const linePath = computed(() =>
  coords.value.map((c, i) => `${i === 0 ? 'M' : 'L'}${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(' '),
)

// 面积填充路径（闭合到底部）
const areaPath = computed(() => {
  if (!coords.value.length) return ''
  const base = H - PAD.bottom
  const first = coords.value[0]
  const last = coords.value[coords.value.length - 1]
  return `${linePath.value} L${last.x.toFixed(1)},${base} L${first.x.toFixed(1)},${base} Z`
})

// 水平网格线（4 等分）
const gridLines = computed(() => {
  const innerH = H - PAD.top - PAD.bottom
  return Array.from({ length: 5 }, (_, i) => {
    const y = PAD.top + (innerH * i) / 4
    const val = Math.round(max.value * (1 - i / 4))
    return { y, val }
  })
})
</script>

<template>
  <svg
    class="trend-chart"
    :viewBox="`0 0 ${W} ${H}`"
    preserveAspectRatio="xMidYMid meet"
    role="img"
    aria-label="近 7 天访问趋势"
  >
    <defs>
      <linearGradient id="trendFill" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stop-color="#c6f24e" stop-opacity="0.34" />
        <stop offset="100%" stop-color="#c6f24e" stop-opacity="0" />
      </linearGradient>
      <linearGradient id="trendLine" x1="0" y1="0" x2="1" y2="0">
        <stop offset="0%" stop-color="#4ff0d0" />
        <stop offset="100%" stop-color="#c6f24e" />
      </linearGradient>
    </defs>

    <!-- 网格 + Y 轴刻度 -->
    <g class="grid">
      <template v-for="(g, i) in gridLines" :key="i">
        <line :x1="PAD.left" :y1="g.y" :x2="W - PAD.right" :y2="g.y" />
        <text :x="PAD.left - 10" :y="g.y + 4" text-anchor="end">{{ g.val }}</text>
      </template>
    </g>

    <!-- 面积 + 折线 -->
    <path :d="areaPath" fill="url(#trendFill)" />
    <path :d="linePath" fill="none" stroke="url(#trendLine)" stroke-width="2.5"
      stroke-linecap="round" stroke-linejoin="round" />

    <!-- 数据点 + X 轴标签 -->
    <g v-for="(c, i) in coords" :key="i" class="pt">
      <circle :cx="c.x" :cy="c.y" r="4.5" class="dot" />
      <title>{{ c.day }} · {{ c.pv }} 次访问</title>
      <text :x="c.x" :y="H - 8" text-anchor="middle" class="xlab">
        {{ c.day.slice(5) }}
      </text>
    </g>
  </svg>
</template>

<style scoped>
.trend-chart {
  width: 100%;
  height: auto;
  display: block;
}

.grid line {
  stroke: rgba(255, 255, 255, 0.07);
  stroke-width: 1;
  stroke-dasharray: 4 5;
}

.grid text {
  fill: #6d7484;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

.dot {
  fill: #05060a;
  stroke: #c6f24e;
  stroke-width: 2.5;
  transition: r 0.15s;
}

.pt:hover .dot {
  r: 6.5;
  filter: drop-shadow(0 0 6px rgba(198, 242, 78, 0.8));
}

.xlab {
  fill: #8b93a5;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
</style>