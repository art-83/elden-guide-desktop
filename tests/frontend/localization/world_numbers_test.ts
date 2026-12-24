import { worldNumbers } from '../../../src/views/utils/wiki/localization/worldNumbers.ts'
Deno.test('Recover exponent markup without rewriting unrelated numbers', () => {
  const raw = '1Nós, na realidade, somos a coleção de 1013 células.'
  if (
    !worldNumbers('p23810-s4', raw).includes('10¹³') || worldNumbers('p23810-s4', '1013') !== '1013'
  ) throw Error('Incorrect exponent')
  if (
    worldNumbers('p23810-s4', 'água (H20)') !== 'água (H₂O)' ||
    worldNumbers('p23810-s1', raw) !== raw
  ) throw Error('Correction outside context')
})
Deno.test('Poison damage retains the base value and 90 second duration', () => {
  const text = worldNumbers(
    'p26530-s2',
    ' acordos (0.07% Max HP) + 7 por segundo durante 90 segundos.',
  )
  if (
    !text.includes('0,07%') || !text.includes('+ 7 por segundo durante 90 segundos') ||
    worldNumbers('p26530-s2', text) !== text
  ) throw Error('Unstable poison damage text')
})
