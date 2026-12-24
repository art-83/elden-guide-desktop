export type OverlayBox = { x: number; y: number; width: number; height: number }
export function adjustOverlay(
  box: OverlayBox,
  dx: number,
  dy: number,
  resize: boolean,
  screenWidth: number,
  screenHeight: number,
): OverlayBox {
  const clamp = (n: number, min: number, max: number) => Math.max(min, Math.min(max, Math.round(n)))
  const width = clamp(box.width + (resize ? dx : 0), 200, screenWidth - (resize ? box.x : 0))
  const height = clamp(box.height + (resize ? dy : 0), 180, screenHeight - (resize ? box.y : 0))
  return {
    x: clamp(box.x + (resize ? 0 : dx), 0, screenWidth - width),
    y: clamp(box.y + (resize ? 0 : dy), 0, screenHeight - height),
    width,
    height,
  }
}

type Point = { clientX: number; clientY: number; screenX: number; screenY: number }

export function overlayDrag(origin: OverlayBox, start: Point, resize: boolean) {
  // WebKitGTK rounds screen coordinates but keeps fractional local coordinates.
  // Subpixel differences do not establish a separate screen coordinate space.
  const global = (start.screenX !== 0 || start.screenY !== 0) &&
    (Math.abs(start.screenX - start.clientX) > 1 || Math.abs(start.screenY - start.clientY) > 1)
  return (applied: OverlayBox, pointer: Point, width: number, height: number) => {
    if (global && !resize) {
      return adjustOverlay(
        origin,
        pointer.screenX - start.screenX,
        pointer.screenY - start.screenY,
        false,
        width,
        height,
      )
    }
    // Local deltas measure the remaining distance to the grab point. Never
    // add them to a position that is still queued for the compositor.
    // GTK can acknowledge a margin before Wayland delivers the corresponding
    // pointer motion. Dampen subsequent corrections while the surface catches up.
    const gain = resize || applied === origin ? 1 : 0.45
    const correction = (delta: number) => Math.abs(delta) <= 2 ? delta : delta * gain
    return adjustOverlay(
      resize ? origin : applied,
      correction(pointer.clientX - start.clientX),
      correction(pointer.clientY - start.clientY),
      resize,
      width,
      height,
    )
  }
}

export type DragSample = {
  at: number
  kind: 'begin' | 'move' | 'send' | 'ack' | 'end' | 'cancel'
  x: number
  y: number
  clientDX: number
  clientDY: number
  screenDX: number
  screenDY: number
}

export function dragRecorder(start: Point, origin: OverlayBox) {
  const samples: DragSample[] = []
  function record(kind: DragSample['kind'], box: OverlayBox, pointer: Point = start) {
    if (samples.length >= 2048) samples.splice(1, 512)
    samples.push({
      kind,
      at: Date.now(),
      x: box.x,
      y: box.y,
      clientDX: pointer.clientX - start.clientX,
      clientDY: pointer.clientY - start.clientY,
      screenDX: pointer.screenX - start.screenX,
      screenDY: pointer.screenY - start.screenY,
    })
  }
  record('begin', origin)
  return { record, samples }
}
