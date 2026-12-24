export const statGroups = [
  { title: 'Poder de ataque', size: 6 },
  { title: 'Guarda', size: 6 },
  { title: 'Escalonamento', size: 5 },
  { title: 'Requisitos', size: 5 },
]

export function upgradeGroups(headers: { title: string; span: number }[], width: number) {
  if (
    headers.length !== 4 || headers[0].title !== 'Poder de ataque' ||
    headers.some(({ span }) => span < 1)
  ) return []
  let start = 1
  const groups = headers.map(({ title, span }) => {
    const first = start
    start += span
    return { title, first, end: start }
  })
  return start === width ? groups : []
}

export function matchesStats(index: number, title: string | undefined, widths: number[]) {
  const group = statGroups[index]
  return group !== undefined && title === group.title && widths.length === 2 &&
    widths.every((width) => width === group.size)
}

export function missingStatValue(labels: boolean[], expected: number) {
  if (labels.length !== expected * 2 - 1) return -1
  for (let i = 0; i < labels.length - 1; i += 2) {
    if (!labels[i]) return -1
    if (labels[i + 1]) return i + 1
  }
  return -1
}

export function upgradeLabel(title: string) {
  if (title.startsWith('Aprimoramentos máximos')) return 'Máximo'
  const affinity = title.split(' com afinidade ').at(-1)?.replace(/^de /, '')
  return affinity ? affinity[0].toUpperCase() + affinity.slice(1) : title
}

export function flatWeaponGroups(lines: string[]) {
  let index = lines.indexOf(statGroups[0].title)
  if (index < 1) return []
  const groups = []
  for (const { title, size } of statGroups) {
    if (lines[index] !== title) return []
    groups.push({ index, size })
    index += size * 2 + 1
  }
  return lines[index] === 'Habilidade' ? groups : []
}
