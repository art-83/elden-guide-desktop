/// <reference lib="dom" />
/// <reference lib="dom.iterable" />
import { columnRepair } from '../../../src/views/utils/wiki/layout/tableRepair.ts'

Deno.test('oversized section headings match the inventory columns', () => {
  if (columnRepair([[1, 1, 1, 1, 1], [6], [6], [1, 1, 1, 1, 1]]) !== 'heading') {
    throw Error('Expected heading')
  }
})

Deno.test('paired hand cells retain equal spans', () => {
  if (columnRepair([[2, 2], [1, 1, 1, 1], [1, 1], [2, 2]]) !== 'paired') {
    throw Error('Expected paired')
  }
})

Deno.test('a single split comparison can be checked for a repeated label', () => {
  if (columnRepair([[1, 1], [1, 1], [1, 1, 1, 1], [1, 1]]) !== 'comparison') {
    throw Error('Expected comparison')
  }
})

Deno.test('irregular data rows and valid tables are left alone', () => {
  for (
    const rows of [[], [[]], [[1, 1], [1, 1]], [[1, 1], [1, 1, 1]], [[2, 2], [5]], [[2, 2], [
      1,
      1,
      1,
    ]]]
  ) {
    if (columnRepair(rows)) throw Error('Unexpected repair')
  }
})
