import { eniaText } from '../../../src/views/utils/wiki/localization/eniaText.ts'
Deno.test('Enia addresses the Tarnished after obtaining two Great Runes', () => {
  if (eniaText('Bom trabalho, corajoso Decorado.') !== 'Muito bem, bravo Maculado.') {
    throw Error('Wrong Tarnished title')
  }
  if (
    eniaText('Tanto de ti como eles fazem o jovem Gideon.') !==
      'tanto de você quanto do jovem Gideon.'
  ) throw Error('Incorrect comparison')
})
Deno.test('Enia dialogue preserves unrelated text and surrounding spaces', () => {
  if (eniaText(' o Decorado ') !== ' o Maculado ' || eniaText('Outro texto') !== 'Outro texto') {
    throw Error('Unexpected replacement')
  }
})
