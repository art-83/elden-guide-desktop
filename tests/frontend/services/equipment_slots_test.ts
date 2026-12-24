import { startingClass } from '../../../src/views/utils/profile.ts'
import { baseName } from '../../../src/views/utils/equipmentArt.ts'
import { equipmentSlots } from '../../../src/views/utils/equipmentSlots.ts'

Deno.test('equipment slots keep their order and mark empty ones', () => {
  const equipment = {
    available: true,
    rightHand: [{}, { itemId: 1, name: 'Uchigatana' }, {}],
    leftHand: [{}, {}, {}],
    armor: { head: {}, chest: { itemId: 2 }, arms: {}, legs: {} },
    talismans: [{ itemId: 3 }, {}, {}, {}],
  }
  const groups = equipmentSlots(equipment)
  const filled = groups.flatMap((g) => g.slots).filter((s) => s.item).map((s) =>
    s.key
  )
  if (filled.join() !== 'rightHand1,armor1,talismans0') {
    throw Error('Wrong slots: ' + filled)
  }
  if (groups.map((g) => g.slots.length).join() !== '3,3,4,4') {
    throw Error('Wrong groups')
  }
  if (equipmentSlots({ ...equipment, available: false }).length) {
    throw Error('Unexpected slots')
  }
})

Deno.test('upgraded items share the wiki page of the base item', () => {
  if (baseName('Flask of Crimson Tears +3') !== 'Flask of Crimson Tears') {
    throw Error('Wrong name')
  }
})

Deno.test('all 34 equipment positions fit the eight profile groups', () => {
  const empty = (length: number) => Array.from({ length }, () => ({}))
  const groups = equipmentSlots({
    available: true,
    rightHand: empty(3),
    leftHand: empty(3),
    arrows: empty(2),
    bolts: empty(2),
    armor: { head: {}, chest: {}, arms: {}, legs: {} },
    talismans: empty(4),
    quickItems: empty(10),
    pouch: empty(6),
  })
  if (
    groups.length !== 8 ||
    new Set(groups.flatMap((g) => g.slots.map((s) => s.key))).size !== 34
  ) throw Error('Missing equipment slots')
})

Deno.test('class translation uses the service name for matching wiki art', () => {
  if (
    startingClass('Prisoner')?.pt !== 'Prisioneiro' ||
    startingClass('Samurai')?.name !== 'Samurai' ||
    startingClass('Confessor')?.en !== 'Confessor' || startingClass()
  ) throw Error('Incorrect class translation')
})
