import {
  adjustOverlay,
  dragRecorder,
  overlayDrag,
} from '../../../src/views/utils/overlay.ts'
Deno.test('native overlay stays on screen during dragging and resizing', () => {
  const box = { x: 32, y: 32, width: 296, height: 328 }
  const moved = adjustOverlay(box, -100, 300, false, 800, 600)
  if (moved.x !== 0 || moved.y !== 272 || moved.width !== 296) {
    throw Error('drag bounds')
  }
  const large = adjustOverlay(box, 1000, 1000, true, 800, 600)
  if (large.width !== 768 || large.height !== 568 || large.x !== 32) {
    throw Error('resize bounds')
  }
  const small = adjustOverlay(box, -1000, -1000, true, 800, 600)
  if (small.width !== 200 || small.height !== 180) throw Error('minimum size')
})

const origin = { x: 32, y: 32, width: 296, height: 328 }
function point(x: number, y: number, offset = 0) {
  return { clientX: x, clientY: y, screenX: x + offset, screenY: y + offset }
}
Deno.test('screen drag stays anchored when the window catches up late', () => {
  const position = overlayDrag(origin, point(100, 100, 32), false)
  const first = position(origin, point(130, 130, 32), 800, 600)
  const delayed = position(first, point(130, 130, 32), 800, 600)
  const caughtUp = position(delayed, point(100, 100, 62), 800, 600)
  for (const p of [first, delayed, caughtUp]) {
    if (p.x !== 62 || p.y !== 62) throw Error('cursor drift')
  }
})
Deno.test('local Wayland events use the last applied box and ignore queued positions', () => {
  const position = overlayDrag(origin, point(100, 100), false)
  for (let i = 1; i <= 30; i++) {
    const target = position(origin, point(100 + i, 100 - i), 800, 600)
    if (target.x !== 32 + i || target.y !== 32 - i) {
      throw Error('drag overshoot')
    }
  }
  const applied = position(origin, point(130, 70), 800, 600)
  const steady = position(applied, point(100, 100), 800, 600)
  if (steady.x !== 62 || steady.y !== 2) throw Error('unexpected feedback')
})
Deno.test('resize returns to the starting size after hitting the minimum', () => {
  const resize = overlayDrag(origin, point(295, 327), true)
  const min = resize(origin, point(0, 0), 800, 600)
  const result = resize(min, point(295, 327), 800, 600)
  if (result.width !== 296 || result.height !== 328) throw Error('resize drift')
})

Deno.test('drag diagnostics preserve the anchor and cap pointer samples', () => {
  const trace = dragRecorder(point(100, 120, 32), origin)
  for (let i = 0; i < 5000; i++) {
    trace.record('move', origin, point(112, 118, 45))
  }
  const last = trace.samples.at(-1)!
  if (
    trace.samples[0].kind !== 'begin' || trace.samples.length > 2048 ||
    last.clientDX !== 12 || last.clientDY !== -2 || last.screenDX !== 25
  ) throw Error('bad trace')
})

Deno.test('fractional WebKit coordinates follow the surface instead of snapping back', () => {
  const start = {
    clientX: 104.26171875,
    clientY: 99.20703125,
    screenX: 104,
    screenY: 99,
  }
  const position = overlayDrag(origin, start, false)
  const moved = position(
    origin,
    { ...start, clientX: 204.26171875, screenX: 204 },
    800,
    600,
  )
  const stable = position(moved, start, 800, 600)
  if (stable.x !== 132 || stable.y !== 32) throw Error('snapped to origin')
  const delayed = position(
    moved,
    { ...start, clientX: 204.26171875, screenX: 204 },
    800,
    600,
  )
  if (delayed.x >= 200) throw Error('applied stale movement at full speed')
})

Deno.test('consecutive rightward samples do not oscillate as local coordinates change', () => {
  const box = { ...origin, x: 1078, y: 295 }
  const start = {
    clientX: 100.73828125,
    clientY: 90.79296875,
    screenX: 101,
    screenY: 91,
  }
  const position = overlayDrag(box, start, false)
  let applied = { ...box, x: 1040 }
  // Reconstruct cursor travel from local offsets and the preceding GTK margins.
  for (
    const [margin, delta] of [[1040, 235.33984375], [1314, -11.43359375], [
      1067,
      246.61328125,
    ], [1325, -5.9296875]]
  ) {
    const x = start.clientX + margin + delta - applied.x
    const next = position(
      applied,
      { ...start, clientX: x, screenX: Math.round(x) },
      1920,
      1080,
    )
    if (next.x < applied.x || next.x > margin + delta + 1) {
      throw Error('reversed or overshot')
    }
    applied = next
  }
})
