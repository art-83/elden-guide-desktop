import { tarnished } from '../../../src/views/utils/wiki/localization/tarnished.ts'

Deno.test('Character terminology is limited to matching wiki sections', () => {
  for (
    const [section, original, expected] of [
      ['p20509-s1', 'a longa marcha dos Decorados', 'a longa marcha dos Maculados'],
      ['p20604-s122', 'um manchado para ser caçado', 'um Maculado para ser caçado'],
      ['p22309-s1', 'legado manchado pelo sangue', 'legado manchado pelo sangue'],
      ['p20509-s1', 'Decorado com ouro', 'Decorado com ouro'],
      ['p20509-s1', 'tecido manchado de sangue', 'tecido manchado de sangue'],
      ['p9999-s1', 'Manchado', 'Manchado'],
    ]
  ) if (tarnished(section, original) !== expected) throw Error('Wrong text in ' + section)
})
Deno.test('Invader names and item titles remain distinct', () => {
  const value = 'Anastasia, Comer Decorado e Festering Sangrenta Dedo'
  const result = tarnished('p21679-s1', value)
  if (
    result !== 'Anastasia, Devoradora de Maculados e Dedo Sangrento Purulento' ||
    tarnished('p21679-s1', result) !== result
  ) throw Error('Wrong invader names')
})
