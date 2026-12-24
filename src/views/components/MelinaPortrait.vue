<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { portraitSizes } from '../utils/portrait'

const props = defineProps<{ src: string }>()
const emit = defineEmits<{ ready: [] }>()
const surface = ref<HTMLCanvasElement>()
const image = new Image()
const levels = new Map<number, HTMLCanvasElement>()
let frame = 0
let rendered = 0

function draw() {
  const canvas = surface.value
  if (!canvas || !image.naturalWidth) return
  const sizes = portraitSizes(
    image.naturalWidth,
    canvas.getBoundingClientRect().width,
    globalThis.devicePixelRatio,
  )
  const target = sizes.at(-1)
  if (!target || target === rendered) return
  let source: CanvasImageSource = image
  for (const size of sizes) {
    const cached = levels.get(size)
    if (cached && size !== target) {
      source = cached
      continue
    }
    const dest: HTMLCanvasElement = size === target ? canvas : document.createElement('canvas')
    dest.width = dest.height = size
    const ctx = dest.getContext('2d')
    if (!ctx) return
    ctx.imageSmoothingEnabled = true
    ctx.imageSmoothingQuality = 'high'
    ctx.drawImage(source, 0, 0, size, size)
    if (dest !== canvas) levels.set(size, dest)
    source = dest
  }
  if (!rendered) emit('ready')
  rendered = target
}

function schedule() {
  cancelAnimationFrame(frame)
  frame = requestAnimationFrame(draw)
}
const observer = new ResizeObserver(schedule)
onMounted(() => {
  image.onload = schedule
  image.src = props.src
  if (surface.value) observer.observe(surface.value)
  globalThis.addEventListener('resize', schedule)
})
onUnmounted(() => {
  image.onload = null
  observer.disconnect()
  globalThis.removeEventListener('resize', schedule)
  cancelAnimationFrame(frame)
})
</script>
<template>
  <canvas ref="surface" width="1" height="1" aria-hidden="true"></canvas>
</template>
