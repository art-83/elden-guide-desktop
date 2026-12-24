import { inventoryGroups, itemName } from '../../../src/views/utils/inventory.ts'
import { fetchInventory } from '../../../src/views/services/character.ts'
import type { InventoryItem } from '../../../src/views/types/character.ts'

const item = (name: string, category: string, more: Partial<InventoryItem> = {}) =>
  ({ itemId: 1, name, category, quantity: 1, place: 'inventory', ...more }) as InventoryItem
const items = [
  item('Smithing Stone [1]', 'bolstering_materials', { translation: 'Pedra de Forja [1]' }),
  item('Uchigatana', 'melee_armaments', { upgrade: 3 }),
  item('Club', 'melee_armaments'),
  item('About Dodging', 'info'),
  item('', 'new_category', { itemId: 9 }),
]
const names = (...args: [string?, string?]) =>
  inventoryGroups(items, 'pt', ...args).map((g) =>
    g.key + ':' + g.items.map((i) => itemName(i, 'pt')).join()
  ).join(' ')

Deno.test('inventory groups hide notes and accept searches in both languages', () => {
  const cases: [string, string][] = [
    [
      names(),
      'melee_armaments:Club,Uchigatana +3 bolstering_materials:Pedra de Forja [1] other:#9',
    ],
    [names('info'), 'info:About Dodging'],
    [names('', 'dodging'), 'info:About Dodging'],
    [names('', 'PÉDRA forja'), 'bolstering_materials:Pedra de Forja [1]'],
    [names('', 'smithing'), 'bolstering_materials:Pedra de Forja [1]'],
    [names('melee_armaments', 'smithing'), ''],
  ]
  for (const [got, want] of cases) if (got !== want) throw Error(`${got} != ${want}`)
})

Deno.test('inventory asks for the selected slot', async () => {
  const host = globalThis as typeof globalThis & { go?: unknown }
  let call: unknown
  host.go = {
    functions: {
      FunctionInterface: {
        Execute(...args: unknown[]) {
          call = args
          return Promise.resolve({ slot: 2, items: [] })
        },
      },
    },
  }
  try {
    await fetchInventory(2)
    if (JSON.stringify(call) !== '["inventory.items",[{"slot":2}]]') throw Error('Wrong request')
  } finally {
    delete host.go
  }
})
