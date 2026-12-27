<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useTheme } from '../lib/theme'

type SmokeVariant = 'dashboard' | 'hero'
type ZoneId = 'right' | 'left' | 'bottom'

interface ZoneSpec {
  id: ZoneId
  xMin: number
  xMax: number
  yMin: number
  yMax: number
  flowX: number
  flowY: number
  minR: number
  maxR: number
}

interface SmokePuff {
  zone: ZoneId
  originX: number
  originY: number
  flowX: number
  flowY: number
  x: number
  y: number
  offsetX: number
  offsetY: number
  vx: number
  vy: number
  baseRadius: number
  radius: number
  age: number
  life: number
  baseAlpha: number
  angle: number
  spin: number
  phase: number
  swayAmp: number
  swayFreq: number
  spriteIdx: number
}

const props = withDefaults(
  defineProps<{
    variant?: SmokeVariant
  }>(),
  {
    variant: 'dashboard',
  },
)

const { isDark } = useTheme()
const canvasRef = ref<HTMLCanvasElement | null>(null)

let rafId = 0
let resizeObserver: ResizeObserver | null = null
let motionQuery: MediaQueryList | null = null
let ctx: CanvasRenderingContext2D | null = null
let width = 0
let height = 0
let puffs: SmokePuff[] = []
let sprites: HTMLCanvasElement[] = []
let elapsedTime = 0
let lastTs = 0
let reducedMotion = false

const pointer = {
  x: -9999,
  y: -9999,
  vx: 0,
  vy: 0,
  active: false,
}

/**
 * Generates an organic multi-lobe volumetric smoke puff sprite on an offscreen canvas.
 */
function createSmokeSprite(r: number, g: number, b: number, maxAlpha: number): HTMLCanvasElement {
  const size = 256
  const canvas = document.createElement('canvas')
  canvas.width = size
  canvas.height = size
  const gctx = canvas.getContext('2d')
  if (!gctx) return canvas

  const cx = size / 2
  const cy = size / 2
  const lobes = [
    { ox: 0, oy: 0, rad: 112, a: maxAlpha },
    { ox: -38, oy: -24, rad: 82, a: maxAlpha * 0.78 },
    { ox: 40, oy: -16, rad: 84, a: maxAlpha * 0.72 },
    { ox: -20, oy: 38, rad: 78, a: maxAlpha * 0.68 },
    { ox: 32, oy: 30, rad: 76, a: maxAlpha * 0.64 },
  ]

  for (const lobe of lobes) {
    const grad = gctx.createRadialGradient(
      cx + lobe.ox,
      cy + lobe.oy,
      0,
      cx + lobe.ox,
      cy + lobe.oy,
      lobe.rad,
    )
    grad.addColorStop(0, `rgba(${r}, ${g}, ${b}, ${lobe.a})`)
    grad.addColorStop(0.36, `rgba(${r}, ${g}, ${b}, ${lobe.a * 0.58})`)
    grad.addColorStop(0.7, `rgba(${r}, ${g}, ${b}, ${lobe.a * 0.18})`)
    grad.addColorStop(1, `rgba(${r}, ${g}, ${b}, 0)`)
    gctx.fillStyle = grad
    gctx.beginPath()
    gctx.arc(cx + lobe.ox, cy + lobe.oy, lobe.rad, 0, Math.PI * 2)
    gctx.fill()
  }

  return canvas
}

function buildSprites() {
  const isDash = props.variant === 'dashboard'
  const scale = isDash ? 0.64 : 1.0

  if (isDark.value) {
    // Obsidian-Blue dark palette: Cobalt #2563eb, Sky #38bdf8, Ice #f1f5ff
    sprites = [
      createSmokeSprite(37, 99, 235, 0.26 * scale),
      createSmokeSprite(56, 189, 248, 0.19 * scale),
      createSmokeSprite(241, 245, 255, 0.095 * scale),
    ]
  } else {
    // Glacial-Blue light mist tailored for crisp light surfaces
    sprites = [
      createSmokeSprite(37, 99, 235, 0.105 * scale),
      createSmokeSprite(56, 189, 248, 0.095 * scale),
      createSmokeSprite(118, 152, 198, 0.075 * scale),
    ]
  }
}

/**
 * Side & perimeter emission zones keep the center reading area calm and unobstructed.
 */
function pickZone(): ZoneSpec {
  const isDash = props.variant === 'dashboard'
  const speedScale = isDash ? 0.62 : 1.0
  const roll = Math.random()

  if (roll < 0.56) {
    return {
      id: 'right',
      xMin: isDash ? 0.74 : 0.68,
      xMax: 1.08,
      yMin: 0.4,
      yMax: 1.08,
      flowX: (-14 - Math.random() * 14) * speedScale,
      flowY: (-22 - Math.random() * 18) * speedScale,
      minR: isDash ? 145 : 135,
      maxR: isDash ? 260 : 260,
    }
  }

  if (roll < 0.84) {
    return {
      id: 'left',
      xMin: -0.08,
      xMax: isDash ? 0.22 : 0.24,
      yMin: 0.06,
      yMax: 0.68,
      flowX: (12 + Math.random() * 12) * speedScale,
      flowY: (-18 - Math.random() * 14) * speedScale,
      minR: isDash ? 120 : 115,
      maxR: isDash ? 225 : 220,
    }
  }

  return {
    id: 'bottom',
    xMin: 0.22,
    xMax: 0.84,
    yMin: 0.84,
    yMax: 1.14,
    flowX: (Math.random() < 0.5 ? -1 : 1) * (10 + Math.random() * 12) * speedScale,
    flowY: (-11 - Math.random() * 11) * speedScale,
    minR: 120,
    maxR: 215,
  }
}

function spawnPuff(existing: SmokePuff | null, initial = false): SmokePuff {
  const isDash = props.variant === 'dashboard'
  const zone = pickZone()
  const sx = (zone.xMin + Math.random() * (zone.xMax - zone.xMin)) * width
  const sy = (zone.yMin + Math.random() * (zone.yMax - zone.yMin)) * height
  const life = isDash ? 10 + Math.random() * 9 : 7 + Math.random() * 7
  const age = initial ? Math.random() * life : 0
  const baseR = zone.minR + Math.random() * (zone.maxR - zone.minR)
  const spriteIdx =
    zone.id === 'left' && Math.random() < 0.45
      ? 2
      : Math.random() < 0.18
        ? 2
        : Math.random() < 0.56
          ? 0
          : 1

  const next: SmokePuff = existing ?? {
    zone: zone.id,
    originX: sx,
    originY: sy,
    flowX: zone.flowX,
    flowY: zone.flowY,
    x: sx,
    y: sy,
    offsetX: 0,
    offsetY: 0,
    vx: 0,
    vy: 0,
    baseRadius: baseR,
    radius: baseR,
    age,
    life,
    baseAlpha: 0.8,
    angle: 0,
    spin: 0,
    phase: 0,
    swayAmp: 20,
    swayFreq: 0.6,
    spriteIdx,
  }

  next.zone = zone.id
  next.originX = sx
  next.originY = sy
  next.flowX = zone.flowX
  next.flowY = zone.flowY
  next.x = sx + zone.flowX * (age * 0.55)
  next.y = sy + zone.flowY * (age * 0.55)
  next.offsetX = 0
  next.offsetY = 0
  next.vx = 0
  next.vy = 0
  next.baseRadius = baseR
  next.radius = baseR
  next.age = age
  next.life = life
  next.baseAlpha = spriteIdx === 2 ? 0.6 + Math.random() * 0.3 : 0.72 + Math.random() * 0.26
  next.angle = Math.random() * Math.PI * 2
  next.spin = (Math.random() - 0.5) * (isDash ? 0.0055 : 0.0085)
  next.phase = Math.random() * Math.PI * 2
  next.swayAmp = isDash ? 12 + Math.random() * 18 : 18 + Math.random() * 26
  next.swayFreq = isDash ? 0.38 + Math.random() * 0.35 : 0.55 + Math.random() * 0.55
  next.spriteIdx = spriteIdx

  return next
}

function initPuffs() {
  const isCompact = window.innerWidth < 640
  const count =
    props.variant === 'dashboard'
      ? isCompact
        ? 14
        : 24
      : isCompact
        ? 26
        : 44

  puffs = []
  for (let i = 0; i < count; i += 1) {
    puffs.push(spawnPuff(null, true))
  }
}

function resize() {
  const canvas = canvasRef.value
  if (!canvas || !canvas.parentElement) return
  const rect = canvas.parentElement.getBoundingClientRect()
  const nextW = Math.max(1, rect.width)
  const nextH = Math.max(1, rect.height)
  if (Math.abs(nextW - width) < 2 && Math.abs(nextH - height) < 2 && puffs.length > 0) {
    return
  }

  width = nextW
  height = nextH
  const dpr = Math.min(window.devicePixelRatio || 1, 1.5)
  canvas.width = Math.round(width * dpr)
  canvas.height = Math.round(height * dpr)
  ctx = canvas.getContext('2d')
  if (ctx) {
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  }

  initPuffs()
  if (reducedMotion) {
    drawFrame(0)
  }
}

function updatePointer(clientX: number, clientY: number) {
  const canvas = canvasRef.value
  if (!canvas) return
  const rect = canvas.getBoundingClientRect()
  const inside =
    clientX >= rect.left - 80 &&
    clientX <= rect.right + 80 &&
    clientY >= rect.top - 80 &&
    clientY <= rect.bottom + 80

  if (!inside) {
    pointer.active = false
    return
  }

  const nx = clientX - rect.left
  const ny = clientY - rect.top
  if (pointer.active) {
    pointer.vx = (nx - pointer.x) * 0.5
    pointer.vy = (ny - pointer.y) * 0.5
  } else {
    pointer.vx = 0
    pointer.vy = 0
  }

  pointer.x = nx
  pointer.y = ny
  pointer.active = true
}

function onMouseMove(event: MouseEvent) {
  updatePointer(event.clientX, event.clientY)
}

function onTouchMove(event: TouchEvent) {
  const touch = event.touches?.[0]
  if (touch) updatePointer(touch.clientX, touch.clientY)
}

function onPointerLeave() {
  pointer.active = false
}

function drawFrame(dt: number) {
  if (!ctx || sprites.length === 0) return
  ctx.clearRect(0, 0, width, height)
  ctx.globalCompositeOperation = isDark.value ? 'screen' : 'source-over'

  const repelRadius = props.variant === 'dashboard' ? 210 : 250
  const repelStrength = props.variant === 'dashboard' ? 2.2 : 3.2

  for (const p of puffs) {
    if (dt > 0) {
      p.age += dt
      if (p.age >= p.life) {
        spawnPuff(p, false)
      }
    }

    const lifeRatio = p.age / p.life
    let lifeFade = 1
    if (lifeRatio < 0.22) {
      lifeFade = lifeRatio / 0.22
    } else if (lifeRatio > 0.65) {
      lifeFade = Math.max(0, 1 - (lifeRatio - 0.65) / 0.35)
    }

    p.radius = p.baseRadius * (0.86 + lifeRatio * 0.42)

    if (dt > 0) {
      p.originX += p.flowX * dt
      p.originY += p.flowY * dt
    }

    const curlX = Math.sin(elapsedTime * p.swayFreq + p.phase) * p.swayAmp
    const curlY = Math.cos(elapsedTime * p.swayFreq * 0.72 + p.phase) * (p.swayAmp * 0.55)
    const naturalX = p.originX + curlX
    const naturalY = p.originY + curlY
    const curX = naturalX + p.offsetX
    const curY = naturalY + p.offsetY

    if (dt > 0 && pointer.active) {
      const dx = curX - pointer.x
      const dy = curY - pointer.y
      const distSq = dx * dx + dy * dy
      const maxR = repelRadius + p.radius * 0.22

      if (distSq < maxR * maxR && distSq > 0.01) {
        const dist = Math.sqrt(distSq)
        const falloff = 1 - dist / maxR
        const force = falloff * falloff * repelStrength
        const nx = dx / dist
        const ny = dy / dist

        p.vx += nx * force
        p.vy += ny * force

        const swirl = p.spriteIdx % 2 === 0 ? 1 : -1
        p.vx += -ny * force * 0.4 * swirl
        p.vy += nx * force * 0.4 * swirl

        p.vx += pointer.vx * falloff * 0.045
        p.vy += pointer.vy * falloff * 0.045
        p.angle += p.spin * (1 + falloff * 5)
      }
    }

    if (dt > 0) {
      p.vx += -p.offsetX * 0.014
      p.vy += -p.offsetY * 0.014
      p.vx *= 0.91
      p.vy *= 0.91
      p.offsetX += p.vx
      p.offsetY += p.vy
      p.angle += p.spin
    }

    p.x = naturalX + p.offsetX
    p.y = naturalY + p.offsetY

    const sprite = sprites[p.spriteIdx % sprites.length]
    const drawSize = p.radius * 2
    ctx.globalAlpha = p.baseAlpha * lifeFade

    ctx.save()
    ctx.translate(p.x, p.y)
    ctx.rotate(p.angle)
    ctx.drawImage(sprite, -p.radius, -p.radius, drawSize, drawSize)
    ctx.restore()
  }

  pointer.vx *= 0.85
  pointer.vy *= 0.85
  ctx.globalAlpha = 1
}

function stopLoop() {
  if (rafId) {
    window.cancelAnimationFrame(rafId)
    rafId = 0
  }
}

function loop(ts: number) {
  rafId = 0
  if (reducedMotion || document.hidden) return

  const dt = lastTs ? Math.min(0.05, (ts - lastTs) / 1000) : 0.016
  lastTs = ts
  elapsedTime += dt
  drawFrame(dt)
  rafId = window.requestAnimationFrame(loop)
}

function startLoop() {
  stopLoop()
  if (reducedMotion || document.hidden) {
    drawFrame(0)
    return
  }
  lastTs = 0
  rafId = window.requestAnimationFrame(loop)
}

function onVisibilityChange() {
  if (document.hidden) {
    stopLoop()
  } else {
    startLoop()
  }
}

function onMotionChange(event: MediaQueryListEvent) {
  reducedMotion = event.matches
  startLoop()
}

watch(isDark, () => {
  buildSprites()
  if (reducedMotion || document.hidden) {
    drawFrame(0)
  }
})

onMounted(() => {
  motionQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
  reducedMotion = motionQuery.matches
  motionQuery.addEventListener('change', onMotionChange)

  buildSprites()
  resize()

  if (typeof ResizeObserver !== 'undefined' && canvasRef.value?.parentElement) {
    resizeObserver = new ResizeObserver(resize)
    resizeObserver.observe(canvasRef.value.parentElement)
  }

  window.addEventListener('mousemove', onMouseMove, { passive: true })
  window.addEventListener('touchmove', onTouchMove, { passive: true })
  window.addEventListener('mouseleave', onPointerLeave, { passive: true })
  window.addEventListener('touchend', onPointerLeave, { passive: true })
  document.addEventListener('visibilitychange', onVisibilityChange)

  startLoop()
})

onBeforeUnmount(() => {
  stopLoop()
  resizeObserver?.disconnect()
  resizeObserver = null
  motionQuery?.removeEventListener('change', onMotionChange)
  motionQuery = null
  window.removeEventListener('mousemove', onMouseMove)
  window.removeEventListener('touchmove', onTouchMove)
  window.removeEventListener('mouseleave', onPointerLeave)
  window.removeEventListener('touchend', onPointerLeave)
  document.removeEventListener('visibilitychange', onVisibilityChange)
  sprites = []
  puffs = []
})
</script>

<template>
  <div :class="['ambient-layer', `is-${variant}`]" aria-hidden="true">
    <div v-if="variant === 'dashboard'" class="ambient-grid"></div>
    <div v-if="variant === 'dashboard'" class="ambient-orb"></div>
    <canvas ref="canvasRef" class="ambient-smoke-canvas"></canvas>
  </div>
</template>

<style scoped>
.ambient-layer {
  pointer-events: none;
  overflow: hidden;
  user-select: none;
  z-index: 0;
}

.ambient-layer.is-dashboard {
  position: fixed;
  inset: 0;
}

.ambient-layer.is-hero {
  position: absolute;
  inset: 0;
  mask-image: linear-gradient(to bottom, #000 0%, #000 78%, transparent 100%);
  -webkit-mask-image: linear-gradient(to bottom, #000 0%, #000 78%, transparent 100%);
}

.ambient-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(to right, var(--grid-line) 1px, transparent 1px),
    linear-gradient(to bottom, var(--grid-line) 1px, transparent 1px);
  background-size: 64px 64px;
  mask-image: radial-gradient(ellipse 84% 66% at 56% 18%, #000 28%, transparent 100%);
  -webkit-mask-image: radial-gradient(ellipse 84% 66% at 56% 18%, #000 28%, transparent 100%);
}

.ambient-orb {
  position: absolute;
  top: -190px;
  right: -130px;
  width: 560px;
  height: 560px;
  border-radius: 50%;
  background: radial-gradient(circle, var(--orb-color) 0%, transparent 68%);
  filter: blur(90px);
}

.ambient-smoke-canvas {
  position: relative;
  display: block;
  width: 100%;
  height: 100%;
}

@media (max-width: 640px) {
  .ambient-orb {
    width: 340px;
    height: 340px;
    top: -130px;
    right: -110px;
  }
}
</style>
