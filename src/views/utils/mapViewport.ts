import type { Marker, Point } from '../types/atlas.ts'
export function markerPosition(point: Point, size: number, base: Point) {
  return { left: point.x * size + base.x + 'px', top: point.y * size + base.y + 'px' }
}

export function visibleMarkers(
  markers: Marker[],
  base: Point,
  size: number,
  width: number,
  height: number,
  scale: number,
  selected?: string,
) {
  const divisions = 2 ** Math.max(0, Math.ceil(Math.log2(size / 48)))
  const cells = new Set<number>()
  return markers.filter((m) => {
    const x = m.x * size + base.x, y = m.y * size + base.y
    if (x < -160 || y < -160 || x > width + 160 || y > height + 160) return false
    if (scale >= 6) return true
    const cell = Math.floor(m.x * divisions) * (divisions + 1) + Math.floor(m.y * divisions)
    if (cells.has(cell) && m.id !== selected) return false
    cells.add(cell)
    return true
  })
}

export function tooltipPosition(x: number, y: number, width: number, height: number) {
  const half = Math.min(160, (width - 16) / 2)
  const left = Math.min(width - half - 8, Math.max(half + 8, x))
  const above = y >= height / 2
  const available = Math.max(0, (above ? y : height - y) - 29)
  return {
    left: left + 'px',
    maxHeight: available + 'px',
    '--preview-lines': Math.max(1, Math.min(8, Math.floor((available - 98) / 18))),
    ...(above ? { bottom: height - y + 21 + 'px' } : { top: y + 21 + 'px' }),
  }
}
