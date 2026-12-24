/// <reference lib="dom" />
import { summaryLabels } from '../../../src/views/utils/wiki/layout/summaryLayout.ts'
import {
  flatWeaponGroups,
  statGroups,
} from '../../../src/views/utils/wiki/layout/weaponLayout.ts'
Deno.test('Summary cards retain descriptions and group translated fields', () => {
  const labels = summaryLabels([
    'Localização',
    'A small town',
    'Localizado em',
    'Limgrave',
    'Habitantes',
    'NPCs',
    'Kenneth',
  ])
  if (labels.join() !== '2,4,5') throw Error('Invalid fields')
  if (
    summaryLabels(['Example', 'Unknown']).length ||
    summaryLabels(['Efeito']).length
  ) throw Error('Unexpected summary')
})
Deno.test('Flat weapon conversion requires four complete attribute groups and a property boundary', () => {
  const lines = [
    'Ceifador',
    ...statGroups.flatMap((g) => [g.title, ...Array(g.size * 2).fill('x')]),
    'Habilidade',
  ]
  if (flatWeaponGroups(lines).length !== 4) {
    throw Error('Weapon groups were lost')
  }
  if (flatWeaponGroups(lines.slice(0, -1)).length) {
    throw Error('Missing boundary')
  }
  lines.splice(3, 1)
  if (flatWeaponGroups(lines).length) throw Error('Shifted stat labels')
})

Deno.test('A category heading can start a stat card', () => {
  if (summaryLabels(['Categoria', 'Danos físicos']).join() !== '0') {
    throw Error('Missing category')
  }
})
