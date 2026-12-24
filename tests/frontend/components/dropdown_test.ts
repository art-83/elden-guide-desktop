import { dropdownPosition, optionIndex } from '../../../src/views/utils/dropdown.ts'

const items = ['Armas', 'Áreas de invocação', 'Locais de graça'].map(
  (label) => ({ value: label, label }),
)
Deno.test('dropdown navigation respects boundaries and handles empty lists', () => {
  for (
    const [key, index, expected] of [
      ['Home', 2, 0],
      ['End', 0, 2],
      ['ArrowUp', 0, 0],
      ['ArrowDown', 2, 2],
      ['ArrowUp', 2, 1],
      ['ArrowDown', 0, 1],
    ] as const
  ) {
    if (optionIndex(items, index, key, '') !== expected) throw Error(key)
  }
  if (optionIndex([], 0, 'Home', '') !== -1) throw Error('Empty list')
})
Deno.test('typeahead wraps and ignores accents without changing unmatched values', () => {
  if (
    optionIndex(items, 2, 'a', 'area') !== 1 ||
    optionIndex(items, 1, 'z', 'z') !== 1
  ) throw Error('Unexpected match')
})
Deno.test('menus fit viewport edges and open above low triggers', () => {
  const top = dropdownPosition(
    { width: 440, top: 10, bottom: 46, left: 0 },
    360,
    640,
  )
  const bottom = dropdownPosition(
    { width: 160, top: 210, bottom: 246, left: 250 },
    360,
    260,
  )
  if (
    !('top' in top) || !('bottom' in bottom) || top.width !== '340px' ||
    top.top !== '52px' || top.maxHeight !== '320px' ||
    bottom.left !== '190px' || bottom.bottom !== '56px' ||
    bottom.maxHeight !== '194px'
  ) throw Error('Menu clipped')
})
