/// <reference lib="dom" />
import {
  portugueseTerms,
  restoreReference,
} from '../../../src/views/utils/wiki/localization/wikiTerms.ts'
Deno.test('Loot text and spell labels use game terminology', () => {
  for (
    const [source, expected] of [
      ['Gotas Inimigo', 'Itens deixados pelos inimigos'],
      ['Gotas de ', 'Recompensa de '],
      ['Fendas usadas: 1', 'Espaços usados: 1'],
      ['Tipo de Ortográfico', 'Tipo de magia'],
      ['Gotas caem das paredes pf', 'Lesmas caem das paredes'],
    ]
  ) {
    if (portugueseTerms('p1-s1', source) !== expected) throw Error(source)
  }
})
Deno.test('Missing references are scoped to the supporting sections', () => {
  if (
    restoreReference('p21711-s1', '[[]]', false) !==
      'Furlcalling Finger Remedy' ||
    restoreReference('p738242-s4', '[[]]', true) !== 'Lei da Regressão' ||
    restoreReference('p1-s1', '[[]]', true) !== '[[]]'
  ) throw Error('Wrong item')
})
import { inlineReferences } from '../../../src/views/utils/wiki/wikiReferences.ts'
Deno.test('Only recognized references are relinked in their source order', () => {
  const links = inlineReferences(
    '[Golden Rune [13]](21372.md "Golden Rune (13)), [Golden Rune [10]](21350.md "Golden Rune (10))',
  )
  if (
    links.map((link) => link.id).join() !== '21372,21350' ||
    inlineReferences('[foo](unknown.md)').length
  ) throw Error('Invalid link conversion')
})
import { localizedHeading } from '../../../src/views/utils/wiki/localization/wikiTerms.ts'
Deno.test('Boss counters are not mistaken for item drops', () => {
  if (
    localizedHeading(
      'p26748-s15',
      'Maliketh, a lâmina negra ataca e conta-gotas',
    ) !== 'Ataques de Maliketh, a Lâmina Negra, e como reagir'
  ) throw Error('Incorrect battle heading')
  if (localizedHeading('p26748-s15', 'New heading') !== 'New heading') {
    throw Error('Unexpected override')
  }
})
