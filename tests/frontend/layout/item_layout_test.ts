/// <reference lib="dom" />
import { itemHeader } from '../../../src/views/utils/wiki/layout/itemLayout.ts'
Deno.test('Key items stop before the gallery and allow a final row', () => {
  const label = 'Nome Tipo de Utilização Requer Localização'
  if (itemHeader(label, ['H4', 'H4', 'H3', 'H4']) !== 2 || itemHeader(label, ['H4']) !== 1) {
    throw Error('Invalid row count')
  }
  if (itemHeader('Nome', ['H4']) || itemHeader(label, []) || itemHeader(label, ['H3', 'H4'])) {
    throw Error('Unexpected table')
  }
})
