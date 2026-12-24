export type DropdownOption = { value: string; label: string; detail?: string }

export function dropdownPosition(
  rect: Pick<DOMRect, 'left' | 'top' | 'bottom' | 'width'>,
  width: number,
  height: number,
) {
  const gap = 6, margin = 10
  const below = height - rect.bottom - gap - margin
  const above = rect.top - gap - margin
  const upward = below < 260 && above > below
  const menuWidth = Math.min(rect.width, width - 2 * margin)
  return {
    width: menuWidth + 'px',
    left: Math.max(margin, Math.min(rect.left, width - margin - menuWidth)) + 'px',
    maxHeight: Math.max(0, Math.min(320, upward ? above : below)) + 'px',
    ...(upward ? { bottom: height - rect.top + gap + 'px' } : { top: rect.bottom + gap + 'px' }),
  }
}

export function optionIndex(options: DropdownOption[], index: number, key: string, prefix: string) {
  const n = options.length
  if (!n) return -1
  if (key === 'Home') return 0
  if (key === 'End') return n - 1
  if (key === 'ArrowDown') return Math.min(index + 1, n - 1)
  if (key === 'ArrowUp') return Math.max(index - 1, 0)
  const normalize = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
  const term = normalize(prefix)
  if (term) {
    for (let i = 0; i < n; i++) {
      const next = (Math.max(0, index) + i) % n
      if (normalize(options[next].label).startsWith(term)) return next
    }
  }
  return index
}

export function toggleOptions(selection: Set<string>, values: string[]) {
  const next = new Set(selection)
  const remove = values.every((value) => next.has(value))
  for (const value of values) {
    if (remove) next.delete(value)
    else next.add(value)
  }
  return next
}
