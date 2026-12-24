export function tooltipPosition(
  anchor: Pick<DOMRect, 'top' | 'bottom' | 'left' | 'right'>,
  width: number,
  height: number,
  viewportWidth: number,
  viewportHeight: number,
) {
  const edge = 8
  const x = (anchor.left + anchor.right - width) / 2
  const y = anchor.top >= height + edge * 2 ? anchor.top - height - edge : anchor.bottom + edge
  return {
    left: Math.max(edge, Math.min(x, viewportWidth - width - edge)) + 'px',
    top: Math.max(edge, Math.min(y, viewportHeight - height - edge)) + 'px',
  }
}
export function itemSummary(quote: string, paragraphs: string[]) {
  const clean = (s: string) => s.replace(/\s+/g, ' ').trim()
  const text = clean(quote) || paragraphs.map(clean).find((p) => p.length >= 45) || ''
  return text.length > 230 ? text.slice(0, 227).replace(/\s+\S*$/, '') + '…' : text
}
