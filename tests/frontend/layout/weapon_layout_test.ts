import {
  matchesStats,
  upgradeGroups,
} from '../../../src/views/utils/wiki/layout/weaponLayout.ts'

const headers = [
  { title: 'Poder de ataque', span: 6 },
  { title: 'Escalonamento', span: 5 },
  { title: 'Efeito passivo', span: 1 },
  { title: 'Redução de dano e guarda', span: 7 },
]

Deno.test('Golem halberd upgrade groups cover each stat once and reserve the level column', () => {
  const groups = upgradeGroups(headers, 20)
  const columns = groups.flatMap(({ first, end }) =>
    Array.from({ length: end - first }, (_, i) => first + i)
  )
  if (columns.length !== 19 || columns.some((column, i) => column !== i + 1)) {
    throw Error('Misaligned stats')
  }
  if (groups[2].first !== 12 || groups[3].first !== 13) {
    throw Error('Shifted passive or guard stats')
  }
})

Deno.test('unknown or incomplete layouts stay unfiltered', () => {
  for (
    const layout of [headers.slice(1), [...headers].reverse(), [{
      ...headers[0],
      span: 5,
    }, ...headers.slice(1)]]
  ) {
    if (upgradeGroups(layout, 20).length) {
      throw Error('Unexpected transformation')
    }
  }
})

Deno.test('Portuguese weapon panels require a matching value for each heading', () => {
  const labels = ['Poder de ataque', 'Guarda', 'Escalonamento', 'Requisitos']
  for (const [index, title] of labels.entries()) {
    const width = index < 2 ? 6 : 5
    if (!matchesStats(index, title, [width, width])) {
      throw Error('Missing stat group')
    }
    if (matchesStats(index, title, [width, width - 1])) {
      throw Error('Shifted values')
    }
    if (matchesStats(index, 'Other', [width, width])) {
      throw Error('Unrelated table')
    }
  }
})

import {
  missingStatValue,
  upgradeLabel,
} from '../../../src/views/utils/wiki/layout/weaponLayout.ts'

Deno.test('missing armor stats cannot shift the remaining values', () => {
  if (missingStatValue([true, false, true, true, false], 3) !== 3) {
    throw Error('Missed absent value')
  }
  if (missingStatValue([true, false, true, false], 2) !== -1) {
    throw Error('Changed complete stats')
  }
  if (missingStatValue([true, false, true], 5) !== -1) {
    throw Error('Accepted unknown layout')
  }
})
Deno.test('upgrade tabs keep the translated affinity name', () => {
  if (
    upgradeLabel(
      'Aprimoramentos de Halberd de Golem com afinidade de veneno',
    ) !== 'Veneno'
  ) throw Error('Missing poison tab')
  if (upgradeLabel('Aprimoramentos máximos de Broquel') !== 'Máximo') {
    throw Error('Missing maximum tab')
  }
})
