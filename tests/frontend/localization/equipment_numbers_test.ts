/// <reference lib="dom" />
import { attackCorrection } from '../../../src/views/utils/wiki/localization/equipmentNumbers.ts'
Deno.test('verified attack values move to physical or magic columns', () => {
  for (
    const [id, index, bad, label, col, value] of [[
      'p21445-s20',
      12,
      'Sangue +11 108',
      'Sangue +11',
      1,
      '108',
    ], ['p20806-s17', 8, 'Magia +7 104', 'Magia +7', 2, '104']] as const
  ) {
    const change = attackCorrection(id, index, [bad, bad, bad], [bad, '-', '-'])
    if (change?.label !== label || change.column !== col || change.value !== value) {
      throw Error('Wrong attack correction')
    }
  }
})
Deno.test('other pages, changed labels and occupied attack cells are preserved', () => {
  const labels = Array(3).fill('Sangue +11 108')
  if (
    attackCorrection('p100-s1', 12, labels, ['', '-']) ||
    attackCorrection('p21445-s20', 12, labels, ['', '108']) ||
    attackCorrection('p21445-s20', 12, ['new', ...labels.slice(1)], ['', '-'])
  ) throw Error('Unexpected correction')
})
