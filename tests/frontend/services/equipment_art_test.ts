import { equipmentArt } from '../../../src/views/utils/equipmentArt.ts'

Deno.test('equipment art requires a matching name and a local asset', () => {
  const src = 'a'.repeat(64) + '.png'
  const images = {
    '/status.png': { src },
    '/Uchigatana_elden_ring.png': { src },
    '/other.png': { src: '../external.png', alt: 'Shield' },
  }
  const index = { images, revision: 1, sections: {} }
  if (
    equipmentArt('Uchigatana', index) !== '/wiki-assets/' + src ||
    equipmentArt('Shield', index) || equipmentArt('Unknown', index) ||
    equipmentArt('Test')
  ) throw Error('Invalid artwork')
})
