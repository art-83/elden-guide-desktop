/// <reference lib="dom" />
import { dialogueTargets, sectionTitle } from '../../../src/views/utils/wiki/localization/dialogue.ts'
Deno.test('Dialogue topics retain the original order across alternative endings', () => {
  if (
    dialogueTargets(22499)[4] !== 7 || dialogueTargets(28275)[16] !== 20 ||
    dialogueTargets(29208)[17] !== 22 || dialogueTargets(1).length
  ) throw Error('Invalid dialogue target')
})
Deno.test('Broken heading markup is removed without stripping meaningful brackets', () => {
  if (
    sectionTitle(
        'p22499-s7',
        '\\[\\[]]After obtaining 2 Great Runes',
        false,
      ) !== 'After obtaining 2 Great Runes' ||
    sectionTitle('p22499-s7', '§Após obtenção 2 Grandes Runas', true) !==
      'Após obter duas Grandes Runas' ||
    sectionTitle('p2-s2', '[1]', false) !== '[1]'
  ) throw Error('Bad section title')
})

import { eniaText } from '../../../src/views/utils/wiki/localization/eniaText.ts'
Deno.test('Damaged phonetic quotation marks are restored', () => {
  if (eniaText('□sho·tai·men') !== '「sho·tai·men」') {
    throw Error('Unreadable transcription')
  }
})

Deno.test('Headings show readable item names without encoded URLs', () => {
  const title =
    '") [Smithing Stone \\[9\\]](https://eldenring.wiki.fextralife.com/Stone_%289%29 "Stone (9)")'
  if (sectionTitle('p1-s2', title, false) !== 'Smithing Stone [9]') {
    throw Error('Encoded URL leaked')
  }
  if (sectionTitle('p1-s2', 'Pedra \\[9\\]', true) !== 'Pedra [9]') {
    throw Error('Escaped number')
  }
})
Deno.test('Image sections have navigation labels and malformed wiki images are stripped', () => {
  if (
    sectionTitle('p1-s10', '', false) !== 'Image 10' ||
    sectionTitle(
        'p1-s2',
        '[[File:image.png]] [Rune](https://example.com/Rune)',
        false,
      ) !== 'Rune'
  ) throw Error('Bad image heading')
})
Deno.test('Daggers comparison headings match their sections in Portuguese', () => {
  if (
    sectionTitle('p27893-s6', 'Nome', true) !== 'Comparação de atributos' ||
    sectionTitle('p27893-s19', 'Oculto', true) !== 'Aprimoramento máximo — Oculto' ||
    sectionTitle('p27893-s19', 'Occult', false) !== 'Occult' ||
    sectionTitle('p27893-s1', 'Adagas', true) !== 'Adagas'
  ) throw Error('Unexpected dagger section')
})
