import { useSaved } from '../../../src/views/composables/useSaved.ts'
import { fetchBosses } from '../../../src/views/services/character.ts'
import { bossGroups } from '../../../src/views/utils/profile.ts'

Deno.test('boss names are localized, sorted and split by expansion', () => {
  const list = [
    { title: 'Messmer', dlc: true },
    { title: 'Tree Sentinel', translation: 'Sentinela da Árvore', dlc: false },
    { title: 'Agheel', translation: 'Dragão Voador Agheel', dlc: false },
  ]
  const names = (language: 'pt' | 'en') =>
    JSON.stringify(bossGroups(list, language).map((g) => [g.dlc, g.names]))
  if (
    names('pt') !==
      '[[false,["Dragão Voador Agheel","Sentinela da Árvore"]],[true,["Messmer"]]]' ||
    names('en') !== '[[false,["Agheel","Tree Sentinel"]],[true,["Messmer"]]]' ||
    bossGroups([], 'pt').length
  ) throw Error('Incorrect boss groups')
})

Deno.test('boss progress asks for the selected slot and reports a failed read', async () => {
  const host = globalThis as typeof globalThis & { go?: unknown }
  const calls: unknown[] = []
  let fail = false
  host.go = {
    functions: {
      FunctionInterface: {
        Execute(...args: unknown[]) {
          calls.push(args)
          return fail
            ? Promise.reject(Error('boss list unavailable'))
            : Promise.resolve({ slot: 3, defeated: [], pending: [], unknown: [] })
        },
      },
    },
  }
  const selected = { value: { profile: { slot: 3 } } } as Parameters<typeof useSaved>[0]
  const settle = () => new Promise((resolve) => setTimeout(resolve, 5))
  try {
    const good = useSaved(selected, fetchBosses)
    await settle()
    fail = true
    const bad = useSaved(selected, fetchBosses)
    await settle()
    if (
      JSON.stringify(calls[0]) !== '["bosses.progress",[{"slot":3}]]' ||
      good.data.value?.slot !== 3 || good.failed.value ||
      bad.data.value || !bad.failed.value
    ) throw Error('Incorrect boss request')
  } finally {
    delete host.go
  }
})
