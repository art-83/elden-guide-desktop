import type { Boss, CharacterSummary, EquippedItem } from '../types/character.ts'
import type { Language } from '../types/wiki.ts'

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

export function bossGroups(bosses: Boss[], language: Language) {
  return [false, true].map((dlc) => ({
    dlc,
    names: bosses.filter((boss) => boss.dlc === dlc)
      .map((boss) => (language === 'pt' && boss.translation) || boss.title)
      .sort((a, b) => a.localeCompare(b, language)),
  })).filter(({ names }) => names.length)
}
