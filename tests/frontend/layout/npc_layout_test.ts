import { npcFields, npcIntro } from '../../../src/views/utils/wiki/layout/npcLayout.ts'

const start = ['NPC', 'Informações', 'Localização']
Deno.test('NPC fields support optional names, multiple locations and missing roles', () => {
  const fields = npcFields(['Name', ...start, 'A', 'B', 'Função', 'Voz de'])
  if (
    fields?.type !== 1 || fields.location !== 3 || fields.role !== 6 ||
    fields.voice !== 7
  ) throw Error('Wrong field boundaries')
  if (npcFields([...start, 'A', 'Função', 'NPC', 'Voz de'])?.type !== 0) {
    throw Error('Wrong NPC header')
  }
})
Deno.test('Incomplete and unrelated articles remain unchanged', () => {
  if (
    npcFields([...start, 'Função']) || npcFields(['NPC', 'Função', 'Voz de'])
  ) throw Error('Unexpected match')
})
Deno.test('Portuguese editorial fixes leave names and unrelated prose intact', () => {
  const original =
    'Haight vai pedir a sua ajuda para limpar e limpar Forte Haight'
  const result = npcIntro(original)
  if (
    result !== 'Haight pede sua ajuda para retomar o Forte Haight' ||
    npcIntro(result) !== result
  ) throw Error('Incorrect introduction')
})

Deno.test('Flattened English NPC cards use the same field boundaries', () => {
  const fields = npcFields([
    'NPC',
    'Information',
    'Location',
    'Limgrave',
    'Role',
    'Merchant',
    'Voiced By',
  ])
  if (fields?.role !== 4 || fields.voice !== 6) {
    throw Error('Missing English fields')
  }
})
