import { useReveal } from '../../../src/views/composables/useReveal.ts'

const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

Deno.test('controls survive the gap between the portrait and a button, then hide', async () => {
  const { revealed, reveal, conceal } = useReveal(40)
  if (revealed.value) throw Error('controls must start hidden')
  reveal()
  conceal()
  if (!revealed.value) throw Error('controls hid before the pointer could reach them')
  reveal()
  await wait(80)
  if (!revealed.value) throw Error('returning must cancel the pending hide')
  conceal()
  await wait(80)
  if (revealed.value) throw Error('controls stayed visible after the pointer left')
})
