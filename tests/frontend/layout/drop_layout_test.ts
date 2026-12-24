/// <reference lib="dom" />
/// <reference lib="dom.iterable" />
import { dropFields } from '../../../src/views/utils/wiki/layout/dropLayout.ts'

const headers = [
  'Item',
  'Chance de obtenção',
  'Quantidade',
  'Afetado pela descoberta',
  'Informações adicionais',
]
Deno.test('drop rows split rates, quantity, discovery and notes', () => {
  if (dropFields(' 2.50% x1 Sim N/A', headers).join('|') !== '2.50%|x1|Sim|N/A') {
    throw Error('Incorrect drop fields')
  }
})
Deno.test('ambiguous translations stay together', () => {
  if (dropFields('100% x5 Sem variante SOTE', headers).join('|') !== '100%|x5|Sem variante SOTE') {
    throw Error('Inferred missing data')
  }
  if (dropFields('Missing', headers).length) throw Error('Expected fallback')
})
Deno.test('ranges remain a single rate', () => {
  if (dropFields('4% - 8% N/A', headers.slice(0, 3)).join('|') !== '4% - 8%|N/A') {
    throw Error('Incorrect rate')
  }
})
