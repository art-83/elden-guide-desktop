// Keep each reduction within 2:1 so fine strokes contribute to the final pixels.
export function portraitSizes(source: number, width: number, density: number) {
  if (source <= 0 || width <= 0 || density <= 0) return []
  const target = Math.min(source, Math.max(1, Math.round(width * density)))
  const sizes = []
  for (let size = Math.ceil(source / 2); size > target; size = Math.ceil(size / 2)) {
    sizes.push(size)
  }
  sizes.push(target)
  return sizes
}
