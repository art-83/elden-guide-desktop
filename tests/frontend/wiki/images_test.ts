import { localImage, sectionImages } from '../../../src/views/utils/wiki/images.ts'

const src = 'a'.repeat(64) + '.png'

Deno.test('the reader only resolves local image files', () => {
  if (localImage(src) !== '/wiki-assets/' + src) throw Error('Missing local image')
  for (const name of ['../' + src, 'https://example.org/' + src, 'x.svg', src + '?remote']) {
    if (localImage(name)) throw Error('Unsafe image')
  }
})

Deno.test('image references stay within their revision and section', () => {
  const index = {
    revision: 42,
    sections: { 'p1-s1': ['one', 'one', 'bad', 'missing'] },
    images: { one: { src }, bad: { src: 'file:///bad.png' } },
  }
  if (sectionImages(index, 42, 'p1-s1').size !== 1) throw Error('Missing image')
  if (sectionImages(index, 41, 'p1-s1').size) throw Error('Wrong revision')
  if (sectionImages(index, 42, 'p1-s2').size) throw Error('Wrong section')
})
