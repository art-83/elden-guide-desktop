import { characterName } from '../../../src/views/utils/wiki/localization/characterNames.ts'

Deno.test('Portuguese character names preserve identities across roles', () => {
  for (
    const [id, original, expected] of [
      [21367, 'Dinamarquês de folha seca', 'Dane Folha Seca'],
      [21374, 'Dinamarquês de folha seca (Chefe)', 'Dane Folha Seca (Chefe)'],
      [22309, 'Eleonora, Violeta Sangrenta Dedo', 'Eleonora, Dedo Sangrento Violeta'],
    ] as const
  ) {
    if (characterName(id, original) !== expected) throw Error('Unexpected name for ' + id)
  }
})
Deno.test('Corrections require matching IDs and original translations', () => {
  for (
    const [id, title] of [[0, 'Tropos'], [22998, 'Thops'], [
      22309,
      'Eleonora, Violet Bloody Finger',
    ], [25509, 'Uma nova tradução']] as const
  ) {
    if (characterName(id, title) !== title) throw Error('Unexpected replacement')
  }
})
