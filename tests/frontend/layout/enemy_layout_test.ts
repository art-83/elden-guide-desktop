/// <reference lib="dom" />
import { enemyFields } from '../../../src/views/utils/wiki/layout/enemyLayout.ts'

Deno.test('Invaders preserve their type, location and multiple drops', () => {
  const fields = enemyFields(['NPC invasor', '', 'Localização', 'Church', 'Gotas', 'Runes', 'Item'])
  if (fields?.location !== 2 || fields.drops !== 4) throw Error('Missing invader details')
})
Deno.test('Bosses keep the affinity labels separate even with absent values', () => {
  const fields = enemyFields([
    'Boss',
    '',
    'Localizações e recompensas',
    'A',
    'B',
    'PV',
    '120',
    'Resistências',
    'Fraquezas',
  ])
  if (fields?.health !== 5 || fields.strong !== 7 || fields.weak !== 8) {
    throw Error('Wrong affinity boundaries')
  }
})
Deno.test('Incomplete cards and unrelated location text remain untouched', () => {
  if (
    enemyFields(['Localização', 'Gotas']) ||
    enemyFields(['Boss', 'Localizações e recompensas', 'PV']) ||
    enemyFields(['NPC', 'Gotas', 'Localização'])
  ) throw Error('Unexpected card')
})
