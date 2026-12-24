import type { InventoryItem } from '../types/character.ts'
import type { Language } from '../types/wiki.ts'

const categories: [string, string, string][] = [
  ['melee_armaments', 'Armas corpo a corpo', 'Melee armaments'],
  ['ranged_and_catalysts', 'Distância e catalisadores', 'Ranged and catalysts'],
  ['shields', 'Escudos', 'Shields'],
  ['arrows_and_bolts', 'Flechas e virotes', 'Arrows and bolts'],
  ['head', 'Elmos', 'Head armor'],
  ['chest', 'Peitorais', 'Chest armor'],
  ['arms', 'Manoplas', 'Arm armor'],
  ['legs', 'Grevas', 'Leg armor'],
  ['talismans', 'Talismãs', 'Talismans'],
  ['sorceries', 'Feitiços', 'Sorceries'],
  ['incantations', 'Encantamentos', 'Incantations'],
  ['ashes_of_war', 'Cinzas da Guerra', 'Ashes of War'],
  ['ashes', 'Cinzas espirituais', 'Spirit ashes'],
  ['tools', 'Consumíveis', 'Consumables'],
  ['bolstering_materials', 'Aprimoramento', 'Bolstering materials'],
  ['crafting_materials', 'Materiais de criação', 'Crafting materials'],
  ['key_items', 'Itens-chave', 'Key items'],
  ['other', 'Outros', 'Other'],
  ['info', 'Notas e tutoriais', 'Notes and tutorials'],
]
const known = new Set(categories.map(([key]) => key))
const plain = (text: string) => text.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
const group = (item: InventoryItem) => known.has(item.category ?? '') ? item.category! : 'other'

export const itemName = (item: InventoryItem, language: Language) =>
  ((language === 'pt' && item.translation) || item.name || '#' + item.itemId) +
  (item.upgrade ? ' +' + item.upgrade : '')

/** Tutorial notes stay out unless their category or a search asks for them. */
export function inventoryGroups(
  items: InventoryItem[],
  language: Language,
  category = '',
  query = '',
) {
  const words = plain(query).split(/\s+/).filter(Boolean)
  const found = items.filter((item) => {
    const names = [item.name, item.translation].map((name) => plain(name ?? ''))
    return names.some((name) => words.every((word) => name.includes(word)))
  })
  return categories.map(([key, pt, en]) => ({
    key,
    title: language === 'pt' ? pt : en,
    items: found.filter((item) => group(item) === key)
      .sort((a, b) => itemName(a, language).localeCompare(itemName(b, language), language)),
  })).filter(({ key, items }) =>
    items.length && (category ? key === category : key !== 'info' || words.length)
  )
}
