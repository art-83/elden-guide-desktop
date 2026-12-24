import type { CharacterSummary, EquippedItem } from '../types/character.ts'

export function characterOption(character: CharacterSummary, levelLabel: string) {
  return {
    value: String(character.slot),
    label: character.name,
    detail: levelLabel + ' ' + character.level,
  }
}

export function equipmentNames(items: EquippedItem[]) {
  return items.filter((item) => item.itemId || item.name).map((item) =>
    (item.name || '#' + item.itemId) + (item.upgrade ? ' +' + item.upgrade : '')
  ).join(' · ') || '—'
}

const translations = new Map([
  ['Vagabond', 'Vagante'],
  ['Warrior', 'Guerreiro'],
  ['Hero', 'Herói'],
  ['Bandit', 'Bandido'],
  ['Astrologer', 'Astrólogo'],
  ['Prophet', 'Profeta'],
  ['Prisoner', 'Prisioneiro'],
  ['Wretch', 'Miserável'],
])
export function startingClass(name?: string) {
  return name ? { name, en: name, pt: translations.get(name) ?? name } : undefined
}
