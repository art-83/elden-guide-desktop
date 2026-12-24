import { markerPosition, visibleMarkers } from '../utils/mapViewport.ts'
import { computed, onMounted, onUnmounted, type Ref, ref, watch } from 'vue'
import { artworkFor, zoomAt } from '../utils/atlas.ts'
import { localImage } from '../utils/wiki/images.ts'
import type { Atlas, Layer, Marker, Point } from '../types/atlas.ts'
type ViewportState = {
  data: Ref<Atlas | undefined>
  layer: Ref<Layer>
  selected: Ref<Marker | undefined>
  results: Ref<Marker[]>
}
export function useAtlasViewport(
  { data, layer, selected, results }: ViewportState,
) {
  const artwork = ref<string>()
  let timer = 0

  const viewport = ref<HTMLElement>()
  const width = ref(0), height = ref(0), scale = ref(1)
  const size = computed(() => Math.max(1, Math.min(width.value, height.value) * scale.value))
  watch(() => [data.value, size.value] as const, ([map, pixels], prev) => {
    clearTimeout(timer)
    if (!map) {
      artwork.value = undefined
      return
    }
    const image = artworkFor(map, pixels * globalThis.devicePixelRatio)
    if (!artwork.value || prev?.[0] !== map) artwork.value = localImage(image)
    else {timer = globalThis.setTimeout(() => {
        artwork.value = localImage(image)
      }, 160)}
  }, { flush: 'post' })
  const center = ref<Point>({ x: .5, y: .5 })
  function screen(p: Point) {
    return {
      x: (p.x - center.value.x) * size.value + width.value / 2,
      y: (p.y - center.value.y) * size.value + height.value / 2,
    }
  }
  function coords(p: Point) {
    const pos = screen(p)
    return { transform: 'translate3d(' + pos.x + 'px,' + pos.y + 'px,0)' }
  }
  const offset = computed(() => screen({ x: 0, y: 0 }))
  const tileX = computed(() => Math.floor(offset.value.x / 128) * 128)
  const tileY = computed(() => Math.floor(offset.value.y / 128) * 128)
  const base = computed(() => ({ x: tileX.value, y: tileY.value }))
  const shift = computed(() => ({
    transform: 'translate3d(' + (offset.value.x - base.value.x) + 'px,' +
      (offset.value.y - base.value.y) + 'px,0)',
  }))
  const visible = computed(() =>
    visibleMarkers(
      results.value,
      base.value,
      size.value,
      width.value,
      height.value,
      scale.value,
      selected.value?.id,
    )
  )
  const pinStyle = (p: Point) => markerPosition(p, size.value, base.value)
  function reset() {
    pending = undefined
    scale.value = layer.value === 'ashen' ? 3.4 : 1.45
    center.value = layer.value === 'ashen' ? { x: .47, y: .405 } : { x: .5, y: .53 }
  }
  function focus(p: Point) {
    center.value = { x: p.x, y: p.y }
    scale.value = Math.max(scale.value, 6)
  }
  let frame = 0
  let pending: Point | undefined
  function flushPan() {
    if (pending) clamp(pending)
    pending = undefined
    frame = 0
  }
  function clamp(p: Point) {
    center.value = { x: Math.min(1, Math.max(0, p.x)), y: Math.min(1, Math.max(0, p.y)) }
  }
  function zoom(factor: number, event?: WheelEvent) {
    const next = Math.min(32, Math.max(1, scale.value * factor))
    const rect = viewport.value!.getBoundingClientRect()
    if (event) {
      clamp(
        zoomAt(center.value, next / scale.value, {
          x: (event.clientX - rect.left - width.value / 2) / size.value,
          y: (event.clientY - rect.top - height.value / 2) / size.value,
        }),
      )
    }
    scale.value = next
  }
  let drag: Point | undefined
  function down(e: PointerEvent) {
    if (e.button !== 0 || !viewport.value) return
    drag = { x: e.clientX, y: e.clientY }
    viewport.value.setPointerCapture(e.pointerId)
  }
  function move(e: PointerEvent) {
    if (!drag) return
    pending = {
      x: (pending ?? center.value).x + (drag.x - e.clientX) / size.value,
      y: (pending ?? center.value).y + (drag.y - e.clientY) / size.value,
    }
    if (!frame) frame = requestAnimationFrame(flushPan)
    drag = { x: e.clientX, y: e.clientY }
  }
  const observer = new ResizeObserver(([entry]) => {
    width.value = entry.contentRect.width
    height.value = entry.contentRect.height
  })

  onMounted(() => observer.observe(viewport.value!))
  onUnmounted(() => {
    clearTimeout(timer)
    cancelAnimationFrame(frame)
    observer.disconnect()
  })
  function release() {
    drag = undefined
  }
  return {
    shift,
    base,
    pinStyle,
    artwork,
    viewport,
    size,
    coords,
    visible,
    reset,
    focus,
    zoom,
    down,
    move,
    release,
  }
}
