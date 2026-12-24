import { categories } from './atlas.ts'
import type { Language } from '../types/wiki.ts'

const groups = [
  ['Locations', 'Locais', [
    'Sites of Grace',
    'Locations',
    'Summoning Pools',
    'Waygates',
    'Spiritsprings',
    'Maps',
  ]],
  ['Equipment', 'Equipamentos', [
    'Weapons',
    'Armor',
    'Shields',
    'Ashes of War',
    'Spells',
    'Talismans',
    'Spirit Ashes',
  ]],
  ['Items', 'Itens', [
    'Flask Upgrades',
    'Upgrade Materials',
    'Crafting Materials',
    'Consumables',
    'Key Items',
    'Remembrances',
  ]],
  ['Characters', 'Personagens', ['Bosses', 'NPCs', 'NPC Invaders']],
] as const

export function categoryGroups(available: Set<string>, lang: Language) {
  return groups.map(([en, pt, values]) => ({
    label: lang === 'pt' ? pt : en,
    options: values.filter((value) => available.has(value)).map((value) => ({
      value,
      label: lang === 'pt' ? categories[value] : value,
    })),
  })).filter((g) => g.options.length)
}
