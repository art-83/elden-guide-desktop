import { fetchProfile } from '../../../src/views/services/character.ts'
import {
  characterOption,
  equipmentNames,
} from '../../../src/views/utils/profile.ts'

Deno.test('equipment formatting retains unknown IDs, upgrades and empty groups', () => {
  if (
    equipmentNames([{}]) !== '—' ||
    equipmentNames([{ name: 'Sword', upgrade: 5 }, {}, { itemId: 7 }]) !==
      'Sword +5 · #7'
  ) throw Error('Incorrect equipment')
})
Deno.test('character services send the selected slot to Wails', async () => {
  const host = globalThis as typeof globalThis & { go?: unknown }
  const calls: unknown[] = []
  try {
    host.go = {
      functions: {
        FunctionInterface: {
          Execute(...args: unknown[]) {
            calls.push(args)
            return Promise.resolve({})
          },
        },
      },
    }
    await fetchProfile()
    await fetchProfile(0)
    if (
      JSON.stringify(calls) !==
        JSON.stringify([['character.profile', []], ['character.profile', [{
          slot: 0,
        }]]])
    ) throw Error('Invalid requests')
  } finally {
    delete host.go
  }
})

Deno.test('character dropdown keeps the save slot private and localizes the level', () => {
  const character = { name: 'Elaine', level: 37, slot: 0 }
  const pt = characterOption(character, 'Nível')
  const en = characterOption({ ...character, slot: 7 }, 'Level')
  if (
    pt.label !== 'Elaine' || en.label !== pt.label ||
    pt.detail !== 'Nível 37' ||
    en.detail !== 'Level 37' || pt.value !== '0' || en.value !== '7'
  ) throw Error('Invalid character option')
})
