import { onMounted, onUnmounted, ref } from 'vue'
import { pinWindow, traceDrag, updateOverlay } from '../services/bridge.ts'
import { dragRecorder, overlayDrag } from '../utils/overlay.ts'

export function useOverlay() {
  const native = ref(false)
  const pinned = ref(true)
  let box = { x: 32, y: 32, width: 296, height: 328 }
  let drag: { id: number; position: ReturnType<typeof overlayDrag> } | undefined
  let pending = box
  let trace: ReturnType<typeof dragRecorder> | undefined
  let flushTimer: number | undefined
  function flush() {
    if (trace && trace.samples.some((s) => s.kind === 'move')) void traceDrag(trace.samples)
    trace = undefined
    clearTimeout(flushTimer)
  }
  let frame = 0
  let busy = false
  let disposed = false
  let lastPin: boolean | undefined

  function schedule() {
    if (!busy && !frame && !disposed) frame = requestAnimationFrame(apply)
  }
  async function apply() {
    frame = 0
    const target = pending
    const pin = pinned.value
    if (
      pin === lastPin && target.x === box.x && target.y === box.y &&
      target.width === box.width && target.height === box.height
    ) return
    busy = true
    const recording = trace
    recording?.record('send', target)
    try {
      native.value = await updateOverlay(target, pin)
      recording?.record('ack', target)
      box = target
      lastPin = pin
    } finally {
      busy = false
      if (pending !== target || pin !== pinned.value) schedule()
    }
  }
  onMounted(apply)
  onUnmounted(() => {
    disposed = true
    flush()
    cancelAnimationFrame(frame)
  })
  function pin() {
    pinned.value = !pinned.value
    if (native.value) schedule()
    else pinWindow(pinned.value)
  }
  function begin(e: PointerEvent) {
    if (
      !native.value || drag || e.button !== 0 || !(e.target instanceof Element) ||
      e.target.closest('button,.melina-actions,.melina-tools')
    ) return
    const resize = e.target.closest('.melina-resize') !== null
    flush()
    if (!resize) trace = dragRecorder(e, box)
    drag = { id: e.pointerId, position: overlayDrag(box, e, resize) }
    ;(e.currentTarget as Element).setPointerCapture(e.pointerId)
    e.preventDefault()
  }
  function move(e: PointerEvent) {
    if (!drag || drag.id !== e.pointerId) return
    pending = drag.position(box, e, screen.width, screen.height)
    trace?.record('move', pending, e)
    schedule()
  }
  function end(e: PointerEvent) {
    if (drag?.id !== e.pointerId) return
    drag = undefined
    trace?.record(e.type === 'pointerup' ? 'end' : 'cancel', pending, e)
    if (trace) flushTimer = setTimeout(flush, 200)
  }
  return { native, pinned, pin, begin, move, end }
}
