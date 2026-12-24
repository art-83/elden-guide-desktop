import { categoryGroups } from '../../../src/views/utils/mapCategories.ts'
import { toggleOptions } from '../../../src/views/utils/dropdown.ts'
import {
  markerPosition,
  tooltipPosition,
  visibleMarkers,
} from '../../../src/views/utils/mapViewport.ts'
import { categories, filteredMarkers } from '../../../src/views/utils/atlas.ts'

const markers = ['Sites of Grace', 'Weapons', 'Bosses', 'Spells'].map((
  category,
  index,
) => ({
  id: String(index),
  title: category,
  icon: '',
  category,
  description: '',
  x: 0.5 + index * 0.001,
  y: 0.5,
}))
Deno.test('the category hierarchy covers every marker category once and hides unavailable groups', () => {
  const all = Object.keys(categories)
  for (const lang of ['pt', 'en'] as const) {
    const groups = categoryGroups(new Set(all), lang)
    if (
      groups.length !== 4 ||
      groups.flatMap((g) => g.options.map((o) => o.value)).sort().join() !==
        all.sort().join()
    ) throw Error('Incomplete grouping')
  }
  const sparse = categoryGroups(new Set(['Weapons']), 'pt')
  if (
    sparse.length !== 1 || sparse[0].label !== 'Equipamentos' ||
    sparse[0].options[0].label !== 'Armas'
  ) throw Error('Unexpected options')
})
Deno.test('partial groups can be completed and removed without clearing other choices', () => {
  const initial = new Set(['Sites of Grace', 'Weapons'])
  const both = toggleOptions(initial, ['Weapons', 'Spells'])
  const result = toggleOptions(both, ['Weapons', 'Spells'])
  if (
    initial.size !== 2 || both.size !== 3 || result.size !== 1 ||
    !result.has('Sites of Grace')
  ) throw Error('Incorrect group selection')
  const entries = markers.map((marker) => ({
    marker,
    key: marker.title.toLowerCase(),
  }))
  const search = (s: Set<string>, q = '') =>
    filteredMarkers(entries, q, s, undefined, 'overland')
  const mixed = toggleOptions(initial, ['Bosses'])
  if (
    search(mixed).length !== 3 || search(mixed, 'boss').length !== 1 ||
    search(new Set()).length !== 0
  ) throw Error('Selection ignored')
})
Deno.test('zoom keeps the chosen pin and reveals nearby neighbors at high magnification', () => {
  for (const scale of [1, 2, 4, 6, 9, 13.5, 20.25, 30.375, 32]) {
    const size = scale * 600
    const base = { x: 300 - size / 2, y: 300 - size / 2 }
    const visible = visibleMarkers(markers, base, size, 600, 600, scale, '1')
    if (!visible.includes(markers[1]) || scale >= 6 && visible.length !== 4) {
      throw Error('Missing pin')
    }
    const pos = markerPosition(markers[0], size, base)
    if (pos.left !== '300px' || pos.top !== '300px') throw Error('Pin drifted')
  }
})

Deno.test('marker tooltips stay within the map near corners and on narrow screens', () => {
  const topLeft = tooltipPosition(4, 7, 500, 400)
  const bottomRight = tooltipPosition(498, 397, 500, 400)
  const narrow = tooltipPosition(2, 30, 200, 200)
  if (
    topLeft.left !== '168px' || !('top' in topLeft) || topLeft.top !== '28px' ||
    bottomRight.left !== '332px' || !('bottom' in bottomRight) ||
    bottomRight.bottom !== '24px' || narrow.left !== '100px'
  ) throw Error('Tooltip clipped')
})

Deno.test('rich previews use the larger side and cap the description to the available height', () => {
  const upper = tooltipPosition(300, 180, 600, 400)
  const lower = tooltipPosition(300, 450, 600, 600)
  if (
    !('top' in upper) || upper.maxHeight !== '191px' ||
    upper['--preview-lines'] !== 5 ||
    !('bottom' in lower) || lower.maxHeight !== '421px' ||
    lower['--preview-lines'] !== 8
  ) throw Error('Incorrect preview bounds')
})
