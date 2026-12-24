/// <reference lib="dom" />
import { editorialText, editorialTitle, relatedText } from '../../../src/views/utils/wiki/localization/editorial.ts'

Deno.test('Eleonora names match across titles and references', () => {
  const title = 'Eleonora, Dedo Sangrento Violeta'
  for (
    const previous of ['Eleonora, Violeta Sangrenta Dedo', 'Eleonora, Violet Bloody Finger', title]
  ) {
    if (editorialTitle('História de ' + previous) !== 'História de ' + title) {
      throw Error('Inconsistent name')
    }
  }
  if (editorialTitle("Poleonor's Poleblade") !== editorialTitle("Eleonora's Poleblade")) {
    throw Error('Weapon mismatch')
  }
})
Deno.test('Corrections for Eleonora preserve adjacent links and stay local', () => {
  if (
    editorialText('Ela é a sua mulher ', true) + editorialText('poleslamida', true) !==
      'Ela empunha a Lâmina Dupla de Eleonora'
  ) throw Error('Unexpected weapon wording')
  for (const value of ['Maculado', ' é um ', '3116 ', '#p22309-s1', 'Gotas', '']) {
    if (editorialText(value, false) !== value) throw Error('Unrelated text changed')
  }
})

Deno.test('Weapon and crystal tear instructions stay scoped to their source sections', () => {
  if (
    relatedText(', no ', 'p22302-s2') !== ', na ' || relatedText(', no ', 'p22302-s3') !== ', no '
  ) throw Error('Wrong location wording')
  if (relatedText('Obtido ao derrotar ', 'p27014-s2') !== 'Você recebe a lágrima ao derrotar ') {
    throw Error('Missing reward')
  }
  if (editorialTitle('Chama de Aghel') !== editorialTitle('A chama de Aghel')) {
    throw Error('Mismatched incantation')
  }
})
