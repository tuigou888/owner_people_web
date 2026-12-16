<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

/**
 * 全站统一背景（固定于最底层 z-index:-1，所有页面共享同一套视觉）
 *
 * 分层（自底向上）：
 *   1. base       —— 深色径向底光（酸绿 / 青蓝），纯 CSS
 *   2. blobs      —— 漂移的赛博光斑（酸绿 / 青蓝 / 洋红），纯 CSS，GPU 合成
 *   3. grid       —— 全屏细网格 + 透视 3D 网格地板 + 地平线辉光
 *   4. particles  —— Canvas 粒子网络（三通道霓虹配色，多深度视差 + 指针交互）
 *   5. scan-beam  —— 缓慢扫过的微光光束
 *   6. scanlines  —— CRT 扫描线纹理
 *   7. vignette   —— 边缘暗角，保证内容可读性
 *
 * 性能与兼容：
 *   - 组件为 .client.vue，仅在客户端水合后挂载，绝不阻塞首屏 / SSR 渲染
 *   - 零第三方依赖（不引入 Three.js），背景资源体积≈0，远低于 100KB 预算
 *   - 粒子引擎：颜色缓存、批量分桶绘制、无 sqrt、离屏柔光精灵、出视口/隐藏标签页停帧、
 *     帧耗时过高自动降帧减粒子，目标 60fps 且 CPU 占用 <5%
 *   - 分级降级：prefers-reduced-motion → 纯静态渐变；弱设备（低核 / 低内存 / 触屏 / 省流）
 *     → 减少粒子、关闭指针交互与 3D 网格动画；无 Canvas → 仅 CSS 渐变
 *   - 跟随主题：读取 CSS 变量，data-theme 变化时原地刷新配色
 */
const canvasEl = ref<HTMLCanvasElement | null>(null)

interface Particle {
  x: number
  y: number
  vx: number
  vy: number
  r: number
  depth: number
  color: number // 0 酸绿 / 1 青蓝 / 2 洋红
  phase: number
}

// ---- 调色板：从 CSS 变量读取，主题切换时原地刷新 ----
// 三通道霓虹：酸绿（主色）/ 青蓝 / 洋红（赛博朋克）
const ALPHA_LEVELS = 8
const ACID: string[] = new Array(ALPHA_LEVELS + 1).fill('')
const AQUA: string[] = new Array(ALPHA_LEVELS + 1).fill('')
const PINK: string[] = new Array(ALPHA_LEVELS + 1).fill('')
const PALETTES = [ACID, AQUA, PINK]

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
  const pink = hexToRgb(cs.getPropertyValue('--pink') || '#ff2d78')
  for (let i = 0; i <= ALPHA_LEVELS; i++) {
    const a = (i / ALPHA_LEVELS).toFixed(3)
    ACID[i] = `rgba(${acid},${a})`
    AQUA[i] = `rgba(${aqua},${a})`
    PINK[i] = `rgba(${pink},${a})`
  }
  return { acid, aqua }
}
const BUCKET_COUNT = 3 * (ALPHA_LEVELS + 1)

// ---- 设备能力分级 ----
type Tier = 'off' | 'low' | 'full'
function detectTier(): Tier {
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return 'off'
  const nav = navigator as Navigator & {
    deviceMemory?: number
    connection?: { saveData?: boolean }
  }
  const cores = nav.hardwareConcurrency || 8
  const memory = nav.deviceMemory || 8
  const coarse = window.matchMedia('(pointer: coarse)').matches
  const saveData = !!nav.connection?.saveData
  // 移动端 / 低算力走低特效档，保证可用性与续航
  if (cores <= 4 || memory <= 4 || coarse || saveData) return 'low'
  return 'full'
}

let raf = 0
let stopped = false
let observer: ResizeObserver | null = null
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

  const tier = detectTier()
  // off 档：只保留 CSS 静态层，不启动任何 canvas / 动画类
  if (tier === 'off') {
    host.classList.add('bg-tier-off')
    return true
  }
  if (tier === 'low') host.classList.add('bg-tier-low')

  let hidden = document.hidden
  let w = 0
  let h = 0
  // 每个粒子覆盖的像素面积：值越大粒子越少。低档位上调以减负
  let density = tier === 'low' ? 24000 : 13000
  let particles: Particle[] = []

  // 指针：只记录原始坐标，换算推迟到渲染帧，避免布局抖动
  const pointer = { cx: -1e5, cy: -1e5, active: false, dirty: false }
  let rectLeft = 0
  let rectTop = 0
  // 指针视差强度（营造 3D 纵深）：低档关闭
  const parallax = tier === 'low' ? 0 : 14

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
    const count = Math.max(
      tier === 'low' ? 16 : 24,
      Math.min(tier === 'low' ? 60 : 110, Math.round((w * h) / density)),
    )
    particles = Array.from({ length: count }, () => {
      const depth = 0.35 + Math.random() * 0.65
      const rc = Math.random()
      return {
        x: Math.random() * w,
        y: Math.random() * h,
        vx: (Math.random() - 0.5) * 0.3 * depth,
        vy: (Math.random() - 0.5) * 0.3 * depth,
        r: 0.9 + Math.random() * 1.7,
        depth,
        color: rc < 0.62 ? 0 : rc < 0.84 ? 1 : 2,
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
    const dpr = Math.min(window.devicePixelRatio || 1, tier === 'low' ? 1.5 : 2)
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

    const n = particles.length
    // 位移 + 环绕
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

    // 指针坐标延迟到帧内换算；低档位不启用指针交互
    let px = -1e5
    let py = -1e5
    let hasPointer = false
    if (parallax > 0 && pointer.active && !hidden) {
      hasPointer = true
      if (pointer.dirty) {
        const rect = canvas.getBoundingClientRect()
        rectLeft = rect.left
        rectTop = rect.top
        pointer.dirty = false
      }
      px = pointer.cx - rectLeft
      py = pointer.cy - rectTop
    }
    // 视差基准：屏幕中心
    const cx = w * 0.5
    const cy = h * 0.5
    const ox = hasPointer ? (px - cx) / cx : 0 // -1..1
    const oy = hasPointer ? (py - cy) / cy : 0

    // 邻近连线：平方距离比较，无 sqrt
    for (let i = 0; i < n; i++) {
      const a = particles[i]
      const aColor = a.color
      const aDepth = a.depth
      const ax = a.x + ox * aDepth * parallax
      const ay = a.y + oy * aDepth * parallax
      for (let j = i + 1; j < n; j++) {
        const b = particles[j]
        const dx = ax - (b.x + ox * b.depth * parallax)
        const dy = ay - (b.y + oy * b.depth * parallax)
        const d2 = dx * dx + dy * dy
        const minDepth = aDepth < b.depth ? aDepth : b.depth
        const lim2 = LINK2 * minDepth * minDepth
        if (d2 > lim2) continue

        const k = 1 - d2 / lim2
        const level = (k * 0.42 * minDepth * ALPHA_LEVELS) | 0
        if (level <= 0) continue
        const color = aColor > b.color ? aColor : b.color
        const bucket = linkBuckets[color * (ALPHA_LEVELS + 1) + (level > ALPHA_LEVELS ? ALPHA_LEVELS : level)]
        bucket.push(ax, ay, b.x + ox * b.depth * parallax, b.y + oy * b.depth * parallax)
      }
    }

    // 指针连线（同一套桶，避免额外路径）
    if (hasPointer) {
      const reach = 190
      const reach2 = reach * reach
      for (let i = 0; i < n; i++) {
        const p = particles[i]
        const dx = p.x + ox * p.depth * parallax - px
        const dy = p.y + oy * p.depth * parallax - py
        const d2 = dx * dx + dy * dy
        if (d2 > reach2) continue
        const k = 1 - d2 / reach2
        const level = (k * 0.45 * ALPHA_LEVELS) | 0
        if (level <= 0) continue
        const bucket = linkBuckets[(level > ALPHA_LEVELS ? ALPHA_LEVELS : level)]
        bucket.push(p.x + ox * p.depth * parallax, p.y + oy * p.depth * parallax, px, py)
      }
    }

    // 一次性画完所有连线
    ctx.lineWidth = 0.6
    for (let i = 0; i < BUCKET_COUNT; i++) {
      const seg = linkBuckets[i]
      if (!seg.length) continue
      const colorIdx = (i / (ALPHA_LEVELS + 1)) | 0
      const level = i % (ALPHA_LEVELS + 1)
      ctx.strokeStyle = PALETTES[colorIdx][level]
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
      const twinkle = 0.62 + 0.38 * Math.sin(t / 1500 + p.phase)
      const level = ((0.45 + 0.5 * p.depth) * twinkle * ALPHA_LEVELS) | 0
      const idx = p.color * (ALPHA_LEVELS + 1) + (level > ALPHA_LEVELS ? ALPHA_LEVELS : level)
      dotBuckets[idx].push(p.x + ox * p.depth * parallax, p.y + oy * p.depth * parallax, p.r)
    }

    for (let i = 0; i < BUCKET_COUNT; i++) {
      const dots = dotBuckets[i]
      if (!dots.length) continue
      const colorIdx = (i / (ALPHA_LEVELS + 1)) | 0
      const level = i % (ALPHA_LEVELS + 1)
      ctx.fillStyle = PALETTES[colorIdx][level]
      ctx.beginPath()
      for (let d = 0; d < dots.length; d += 3) {
        ctx.moveTo(dots[d] + dots[d + 2], dots[d + 1])
        ctx.arc(dots[d], dots[d + 1], dots[d + 2], 0, 6.283185307179586)
      }
      ctx.fill()
    }

    // 光标柔光：离屏精灵直绘（低档已被 hasPointer 关闭）
    if (hasPointer) {
      ctx.drawImage(glow, px - 120, py - 120, 240, 240)
    }
  }

  // ---- 帧调度：按目标间隔跳帧 + 自适应降级 ----
  // 满档 60fps，低档 30fps；连续偏慢再降帧减粒子
  let interval = tier === 'low' ? 33 : 16
  let lastFrame = 0
  let costSum = 0
  let costCount = 0
  let degraded = false

  const loop = (t: number) => {
    if (stopped || hidden) {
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
        degraded = true
        interval = tier === 'low' ? 50 : 33
        density = Math.round(density * 1.6)
        build()
        canvas.dataset.degraded = '1'
      }
      costSum = 0
      costCount = 0
    }
  }

  const start = () => {
    if (stopped || hidden || raf) return
    raf = requestAnimationFrame(loop)
  }

  const stop = () => {
    if (raf) cancelAnimationFrame(raf)
    raf = 0
  }

  // ---- 事件 ----
  if (parallax > 0) {
    handleMove = (e: PointerEvent) => {
      pointer.cx = e.clientX
      pointer.cy = e.clientY
      pointer.active = true
      pointer.dirty = true
    }
    // 指针离开窗口时停用交互，避免柔光残留在屏幕边缘
    handleLeave = () => {
      pointer.active = false
      pointer.cx = -1e5
      pointer.cy = -1e5
    }
    window.addEventListener('pointermove', handleMove, { passive: true })
    window.addEventListener('pointerleave', handleLeave, { passive: true })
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
    if (resize()) render(performance.now())
  })
  observer.observe(host)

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
  if (handleVisibility) document.removeEventListener('visibilitychange', handleVisibility)
  if (handleMove) window.removeEventListener('pointermove', handleMove)
  if (handleLeave) window.removeEventListener('pointerleave', handleLeave)
  cleanupTheme?.()
  cleanupTheme = null
  hostEl = null
})
</script>

<template>
  <div class="app-bg" aria-hidden="true">
    <span class="layer base" />
    <span class="layer blobs">
      <i class="blob a" />
      <i class="blob b" />
      <i class="blob c" />
    </span>
    <span class="layer grid">
      <span class="grid-full" />
      <span class="grid-floor" />
      <span class="horizon" />
    </span>
    <canvas ref="canvasEl" class="layer particles" />
    <span class="scan-beam" />
    <span class="layer scanlines" />
    <span class="layer vignette" />
  </div>
</template>

<style scoped>
.app-bg {
  position: fixed;
  inset: 0;
  z-index: -1;
  pointer-events: none;
  overflow: hidden;
  background: var(--bg);
  /* 独立合成层，内部子元素按 DOM 顺序叠放，不干扰上方内容重绘 */
  contain: layout paint style;
}

.layer {
  position: absolute;
  inset: 0;
  pointer-events: none;
}

/* 1. 深色径向底光 */
.base {
  background:
    radial-gradient(1100px 700px at 12% -8%, var(--bg-glow-a), transparent 60%),
    radial-gradient(1000px 800px at 100% 110%, var(--bg-glow-b), transparent 58%),
    var(--bg);
}

/* 2. 漂移赛博光斑 */
.blob {
  position: absolute;
  border-radius: 50%;
  filter: blur(90px);
  will-change: transform;
}
.blob.a {
  width: 640px;
  height: 640px;
  left: -10%;
  top: -18%;
  background: radial-gradient(circle, var(--blob-a), transparent 62%);
  animation: drift-a 28s ease-in-out infinite alternate;
}
.blob.b {
  width: 580px;
  height: 580px;
  right: -8%;
  bottom: -20%;
  background: radial-gradient(circle, var(--blob-b), transparent 64%);
  animation: drift-b 36s ease-in-out infinite alternate;
}
.blob.c {
  width: 460px;
  height: 460px;
  left: 42%;
  top: 36%;
  background: radial-gradient(circle, var(--blob-c), transparent 66%);
  animation: drift-c 42s ease-in-out infinite alternate;
  opacity: 0.8;
}

/* 3a. 全屏细网格（径向渐隐，科技感底纹） */
.grid-full {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(var(--grid-line) 1px, transparent 1px),
    linear-gradient(90deg, var(--grid-line) 1px, transparent 1px);
  background-size: 56px 56px;
  -webkit-mask-image: radial-gradient(ellipse 95% 85% at 50% 40%, #000 25%, transparent 78%);
  mask-image: radial-gradient(ellipse 95% 85% at 50% 40%, #000 25%, transparent 78%);
}

/* 3b. 透视 3D 网格地板 —— 营造空间纵深感 */
.grid {
  perspective: 700px;
  perspective-origin: 50% 100%;
}
.grid-floor {
  position: absolute;
  left: 50%;
  bottom: -12%;
  width: 260%;
  height: 72%;
  transform: translateX(-50%) rotateX(64deg);
  transform-origin: 50% 100%;
  background-image:
    linear-gradient(var(--grid-floor-line) 1px, transparent 1px),
    linear-gradient(90deg, var(--grid-floor-line) 1px, transparent 1px);
  background-size: 60px 60px;
  -webkit-mask-image: linear-gradient(to top, #000 14%, transparent 86%);
  mask-image: linear-gradient(to top, #000 14%, transparent 86%);
  animation: grid-pan 22s linear infinite;
}
.horizon {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 42%;
  background: linear-gradient(to top, var(--horizon-glow), transparent 75%);
}

/* 扫描光束：一道微光自上而下缓慢扫过 */
.scan-beam {
  position: absolute;
  left: 0;
  right: 0;
  top: 0;
  height: 140px;
  background: linear-gradient(to bottom, transparent, var(--beam), transparent);
  animation: beam-sweep 10s linear infinite;
  will-change: transform;
  pointer-events: none;
}

/* CRT 扫描线：极细的横向纹理，营造终端/赛博质感 */
.scanlines {
  background: repeating-linear-gradient(
    to bottom,
    transparent 0,
    transparent 2px,
    var(--scanline) 2px,
    var(--scanline) 3px
  );
}

/* 4. 粒子画布 */
.particles {
  display: block;
  width: 100%;
  height: 100%;
}

/* 5. 边缘暗角，聚焦内容、保证可读性（不遮盖角落光斑） */
.vignette {
  background: radial-gradient(ellipse 85% 75% at 50% 40%, transparent 58%, var(--vignette) 100%);
}

@keyframes drift-a {
  to {
    transform: translate3d(70px, 46px, 0) scale(1.12);
  }
}
@keyframes drift-b {
  to {
    transform: translate3d(-56px, -34px, 0) scale(1.08);
  }
}
@keyframes drift-c {
  to {
    transform: translate3d(40px, -30px, 0) scale(1.15);
  }
}
@keyframes grid-pan {
  from {
    background-position: 0 0, 0 0;
  }
  to {
    background-position: 0 60px, 0 0;
  }
}

@keyframes beam-sweep {
  from {
    transform: translateY(-160px);
  }
  to {
    transform: translateY(110vh);
  }
}

/* 低档位：关闭 3D 网格动画、光斑漂移与扫描光束，节省电量 */
.bg-tier-low .grid-floor,
.bg-tier-low .blob,
.bg-tier-low .scan-beam {
  animation: none;
}
.bg-tier-low .blob {
  opacity: 0.75;
}

/* prefers-reduced-motion：全部静止，仅保留静态渐变 */
.bg-tier-off .grid-floor,
.bg-tier-off .blob,
.bg-tier-off .scan-beam {
  animation: none;
}

@media (prefers-reduced-motion: reduce) {
  .grid-floor,
  .blob,
  .scan-beam {
    animation: none !important;
  }
}
</style>
