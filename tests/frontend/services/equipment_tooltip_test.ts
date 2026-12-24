import {
  itemSummary,
  tooltipPosition,
} from '../../../src/views/utils/equipmentTooltip.ts'

Deno.test('tooltips stay within the viewport near edges', () => {
  const a = tooltipPosition(
    { left: 0, right: 40, top: 10, bottom: 50 },
    320,
    135,
    390,
    600,
  )
  const b = tooltipPosition(
    { left: 350, right: 390, top: 540, bottom: 590 },
    320,
    135,
    390,
    600,
  )
  if (
    a.left !== '8px' || a.top !== '58px' || b.left !== '62px' ||
    b.top !== '397px'
  ) throw Error('Incorrect tooltip position')
})
Deno.test('summaries prefer the item description and skip short stat labels', () => {
  const intro = 'A weapon that can be found in the starting area.'
  if (
    itemSummary('  A   katana. ', [intro]) !== 'A katana.' ||
    itemSummary('', ['STR', intro]) !== intro || itemSummary('', []) !== '' ||
    itemSummary('x'.repeat(300), []).length > 230
  ) throw Error('Incorrect summary')
})
