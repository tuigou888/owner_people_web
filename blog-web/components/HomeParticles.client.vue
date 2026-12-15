<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

/**
 * 首屏粒子网络（性能优化版）
 *
 * 关键优化点：
 * 1. 颜色字符串预生成：alpha 分档后缓存 rgba，杜绝每帧数百次字符串拼接
 * 2. 批量绘制：连线按「颜色 × 亮度档」合并成 ≤18 条路径，光点同理，
 *    把每帧几百次 stroke/fill 降到几十次
 * 3. 去掉 sqrt：全程用平方距离比较，alpha 用平方比例近似
 * 4. 光标柔光用离屏精灵 drawImage，不再每帧 createRadialGradient
 * 5. 指针坐标延迟到渲染帧内换算，避免每次 pointermove 触发强制重排
 * 6. 出视口 / 标签页隐藏时停帧；帧耗时过高自动降级为 30fps 并减少粒子
 */
const canvasEl = ref<HTMLCanvasElement | null>(null)

interface Particle {
  x: number
  y: number
  vx: number
  vy: number
  r: number
  depth: number
  aqua: boolean
  phase: number
}

// ---- 调色板：从 CSS 变量读取，主题切换时原地刷新（数组引用不变）----
const ALPHA_LEVELS = 8

const ACID: string[] = new Array(ALPHA_LEVELS + 1).fill('')
const AQUA: string[] = new Array(ALPHA_LEVELS + 1).fill('')

function hexToRgb(hex: string): string {
  const raw = hex.trim().replace('#', '')
  const full =
    raw.length === 3
      ? raw
          .split('')
          .map((c) => c + c)
          .join('')
      : raw
  const r = parseInt(full.slice(0, 2), 16) || 198
  const g = parseInt(full.slice(2, 4), 16) || 242
  const b = parseInt(full.slice(4, 6), 16) || 78
  return `${r},${g},${b}`
}

function refreshPalette(): { acid: string; aqua: string } {
  const cs = getComputedStyle(document.documentElement)
  const acid = hexToRgb(cs.getPropertyValue('--accent') || '#c6f24e')
  const aqua = hexToRgb(cs.getPropertyValue('--aqua') || '#4ff0d0')
  for (let i = 0; i <= ALPHA_LEVELS; i++) {
    const a = (i / ALPHA_LEVELS).toFixed(3)
    ACID[i] = `rgba(${acid},${a})`
    AQUA[i] = `rgba(${aqua},${a})`
  }
  return { acid, aqua }
}
const BUCKET_COUNT = 2 * (ALPHA_LEVELS + 1)

let raf = 0
let stopped = false
let observer: ResizeObserver | null = null
let io: IntersectionObserver | null = null
let hostEl: HTMLElement | null = null
let handleVisibility: (() => void) | null = null
let handleMove: ((e: PointerEvent) => void) | null = null
let handleLeave: (() => void) | null = null
let cleanupTheme: (() => void) | null = null

// client-only 组件首帧可能拿不到模板 ref，初始化写成可重入函数
const engine = (): boolean => {
  const canvas = canvasEl.value
  if (!canvas) return false
  canvas.dataset.mounted = '1'

  const ctx = canvas.getContext('2d', { alpha: true })
  const host = canvas.parentElement
  if (!ctx || !host) return false
  hostEl = host

  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  let hidden = document.hidden
  let inView = true

  let w = 0
  let h = 0
  let density = 15000 // 每个粒子覆盖的像素面积，性能不足时上调
  let particles: Particle[] = []

  // 指针：只记录原始坐标，换算推迟到渲染帧，避免布局抖动
  const pointer = { cx: -1e5, cy: -1e5, active: false, dirty: false }
  let rectLeft = 0
  let rectTop = 0

  // 批量绘制用的复用数组（每帧清空重用，不产生垃圾）
  const linkBuckets: number[][] = Array.from({ length: BUCKET_COUNT }, () => [])
  const dotBuckets: number[][] = Array.from({ length: BUCKET_COUNT }, () => [])

  // 离屏柔光精灵：颜色随主题变化，一次生成、之后仅 drawImage
  const glow = document.createElement('canvas')
  glow.width = glow.height = 128
  let themeRGB = refreshPalette()

  const buildGlow = () => {
    const gctx = glow.getContext('2d')
    if (!gctx) return
    gctx.clearRect(0, 0, 128, 128)
    const g = gctx.createRadialGradient(64, 64, 0, 64, 64, 64)
    g.addColorStop(0, `rgba(${themeRGB.acid},0.16)`)
    g.addColorStop(1, `rgba(${themeRGB.acid},0)`)
    gctx.fillStyle = g
    gctx.beginPath()
    gctx.arc(64, 64, 64, 0, Math.PI * 2)
    gctx.fill()
  }
  buildGlow()

  const build = () => {
    const count = Math.max(24, Math.min(110, Math.round((w * h) / density)))
    particles = Array.from({ length: count }, () => {
      const depth = 0.35 + Math.random() * 0.65
      return {
        x: Math.random() * w,
        y: Math.random() * h,
        vx: (Math.random() - 0.5) * 0.3 * depth,
        vy: (Math.random() - 0.5) * 0.3 * depth,
        r: 0.7 + Math.random() * 1.5,
        depth,
        aqua: Math.random() < 0.22,
        phase: Math.random() * Math.PI * 2,
      }
    })
  }

  const resize = (): boolean => {
    const rect = canvas.getBoundingClientRect()
    const nw = Math.round(rect.width)
    const nh = Math.round(rect.height)
    if (nw < 2 || nh < 2) return false

    rectLeft = rect.left
    rectTop = rect.top

    if (nw === w && nh === h) return true

    w = nw
    h = nh
    const dpr = Math.min(window.devicePixelRatio || 1, 2)
    canvas.width = Math.floor(w * dpr)
    canvas.height = Math.floor(h * dpr)
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
    canvas.dataset.size = `${w}x${h}@${dpr}`
    build()
    return true
  }

  const LINK = 138
  const LINK2 = LINK * LINK

  const render = (t: number) => {
    ctx.clearRect(0, 0, w, h)

    // 位移 + 环绕
    const n = particles.length
    for (let i = 0; i < n; i++) {
      const p = particles[i]
      p.x += p.vx
      p.y += p.vy
      if (p.x < -24) p.x = w + 24
      else if (p.x > w + 24) p.x = -24
      if (p.y < -24) p.y = h + 24
      else if (p.y > h + 24) p.y = -24
    }

    // 清空桶
    for (let i = 0; i < BUCKET_COUNT; i++) {
      linkBuckets[i].length = 0
      dotBuckets[i].length = 0
    }

    // 邻近连线：平方距离比较，无 sqrt
    let px = 0
    let py = 0
    const hasPointer = pointer.active && !hidden
    if (hasPointer && pointer.dirty) {
      const rect = canvas.getBoundingClientRect()
      rectLeft = rect.left
      rectTop = rect.top
      pointer.dirty = false
    }
    if (hasPointer) {
      px = pointer.cx - rectLeft
      py = pointer.cy - rectTop
    }

    for (let i = 0; i < n; i++) {
      const a = particles[i]
      const aAqua = a.aqua
      const aDepth = a.depth
      for (let j = i + 1; j < n; j++) {
        const b = particles[j]
        const dx = a.x - b.x
        const dy = a.y - b.y
        const d2 = dx * dx + dy * dy
        const minDepth = aDepth < b.depth ? aDepth : b.depth
        const lim2 = LINK2 * minDepth * minDepth
        if (d2 > lim2) continue

        const k = 1 - d2 / lim2 // 平方比例近似线性衰减
        const level = (k * 0.3 * minDepth * ALPHA_LEVELS) | 0
        if (level <= 0) continue
        const color = aAqua || b.aqua ? 1 : 0
        const bucket = linkBuckets[color * (ALPHA_LEVELS + 1) + (level > ALPHA_LEVELS ? ALPHA_LEVELS : level)]
        bucket.push(a.x, a.y, b.x, b.y)
      }
    }

    // 指针连线（同一套桶，避免额外路径）
    if (hasPointer) {
      const reach = 190
      const reach2 = reach * reach
      for (let i = 0; i < n; i++) {
        const p = particles[i]
        const dx = p.x - px
        const dy = p.y - py
        const d2 = dx * dx + dy * dy
        if (d2 > reach2) continue
        const k = 1 - d2 / reach2
        const level = (k * 0.45 * ALPHA_LEVELS) | 0
        if (level <= 0) continue
        const bucket = linkBuckets[(level > ALPHA_LEVELS ? ALPHA_LEVELS : level)]
        bucket.push(p.x, p.y, px, py)
      }
    }

    // 一次性画完所有连线
    ctx.lineWidth = 0.6
    for (let i = 0; i < BUCKET_COUNT; i++) {
      const seg = linkBuckets[i]
      if (!seg.length) continue
      const colorIdx = i > ALPHA_LEVELS ? 1 : 0
      const level = colorIdx ? i - (ALPHA_LEVELS + 1) : i
      ctx.strokeStyle = colorIdx ? AQUA[level] : ACID[level]
      ctx.beginPath()
      for (let s = 0; s < seg.length; s += 4) {
        ctx.moveTo(seg[s], seg[s + 1])
        ctx.lineTo(seg[s + 2], seg[s + 3])
      }
      ctx.stroke()
    }

    // 光点分桶：颜色 × 亮度档
    for (let i = 0; i < n; i++) {
      const p = particles[i]
      const twinkle = 0.55 + 0.45 * Math.sin(t / 1500 + p.phase)
      const level = ((0.32 + 0.55 * p.depth) * twinkle * ALPHA_LEVELS) | 0
      const color = p.aqua ? 1 : 0
      const idx = color * (ALPHA_LEVELS + 1) + (level > ALPHA_LEVELS ? ALPHA_LEVELS : level)
      dotBuckets[idx].push(p.x, p.y, p.r)
    }

    for (let i = 0; i < BUCKET_COUNT; i++) {
      const dots = dotBuckets[i]
      if (!dots.length) continue
      const colorIdx = i > ALPHA_LEVELS ? 1 : 0
      const level = colorIdx ? i - (ALPHA_LEVELS + 1) : i
      ctx.fillStyle = colorIdx ? AQUA[level] : ACID[level]
      ctx.beginPath()
      for (let d = 0; d < dots.length; d += 3) {
        ctx.moveTo(dots[d] + dots[d + 2], dots[d + 1])
        ctx.arc(dots[d], dots[d + 1], dots[d + 2], 0, 6.283185307179586)
      }
      ctx.fill()
    }

    // 光标柔光：离屏精灵直绘
    if (hasPointer) {
      ctx.drawImage(glow, px - 120, py - 120, 240, 240)
    }
  }

  // ---- 帧调度：按目标间隔跳帧 + 自适应降级 ----
  let interval = 24 // ≈40fps
  let lastFrame = 0
  let costSum = 0
  let costCount = 0
  let degraded = false

  const loop = (t: number) => {
    if (stopped || hidden || !inView) {
      raf = 0
      return
    }
    raf = requestAnimationFrame(loop)
    if (t - lastFrame < interval) return
    lastFrame = t

    const t0 = performance.now()
    render(t)
    costSum += performance.now() - t0
    costCount++

    if (costCount >= 45) {
      const avg = costSum / costCount
      canvas.dataset.perf = `${avg.toFixed(2)}ms · ${Math.round(1000 / interval)}fps · ${particles.length}p`
      if (!degraded && avg > 9) {
        // 连续偏慢：先降到 30fps，再削减粒子密度
        degraded = true
        interval = 33
        density = Math.round(density * 1.6)
        build()
        canvas.dataset.degraded = '1'
      }
      costSum = 0
      costCount = 0
    }
  }

  const start = () => {
    if (reduce || stopped || hidden || !inView || raf) return
    raf = requestAnimationFrame(loop)
  }

  const stop = () => {
    if (raf) cancelAnimationFrame(raf)
    raf = 0
  }

  // ---- 事件 ----
  handleMove = (e: PointerEvent) => {
    pointer.cx = e.clientX
    pointer.cy = e.clientY
    pointer.active = true
    pointer.dirty = true
  }

  handleLeave = () => {
    pointer.active = false
    pointer.cx = -1e5
    pointer.cy = -1e5
  }

  // 首帧布局可能未就绪，定时重试
  let tries = 0
  const bootstrap = () => {
    if (resize()) {
      render(0)
      start()
      return
    }
    if (tries++ < 20) setTimeout(bootstrap, 80)
  }
  bootstrap()

  observer = new ResizeObserver(() => {
    if (resize()) render(0)
  })
  observer.observe(host)

  window.addEventListener('pointermove', handleMove, { passive: true })
  host.addEventListener('pointerleave', handleLeave)

  // 滚出视口就停帧（hero 在首屏，向下滚动后无需再算）
  io = new IntersectionObserver(
    (entries) => {
      inView = entries[0].isIntersecting
      if (inView) start()
      else stop()
    },
    { threshold: 0 },
  )
  io.observe(host)

  handleVisibility = () => {
    hidden = document.hidden
    if (hidden) stop()
    else start()
  }
  document.addEventListener('visibilitychange', handleVisibility)

  // 主题切换后重取配色并重绘一帧，浅色主题下粒子才不会"消失"
  const themeObserver = new MutationObserver(() => {
    themeRGB = refreshPalette()
    buildGlow()
    render(performance.now())
  })
  themeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['data-theme'],
  })
  cleanupTheme = () => themeObserver.disconnect()

  return true
}

let bootTries = 0
const boot = () => {
  if (engine()) return
  if (bootTries++ < 60) setTimeout(boot, 50)
}
onMounted(boot)

onBeforeUnmount(() => {
  stopped = true
  if (raf) cancelAnimationFrame(raf)
  raf = 0
  observer?.disconnect()
  observer = null
  io?.disconnect()
  io = null
  if (handleVisibility) document.removeEventListener('visibilitychange', handleVisibility)
  if (handleMove) window.removeEventListener('pointermove', handleMove)
  if (handleLeave && hostEl) hostEl.removeEventListener('pointerleave', handleLeave)
  cleanupTheme?.()
  cleanupTheme = null
  hostEl = null
})
</script>

<template>
  <canvas ref="canvasEl" class="particles" aria-hidden="true" />
</template>

<style scoped>
.particles {
  position: absolute;
  inset: 0;
  z-index: 1;
  display: block;
  width: 100%;
  height: 100%;
  pointer-events: none;
  /* 独立合成层，避免影响下方内容重绘 */
  contain: layout paint style;
}
</style>
