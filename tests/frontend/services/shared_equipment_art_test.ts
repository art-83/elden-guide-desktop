/// <reference lib="dom" />
/// <reference lib="dom.iterable" />
import { useEquipmentArt } from '../../../src/views/composables/shared/useEquipmentArt.ts'

Deno.test('equipment art callers share downloads and keep separate results', async () => {
  const host = globalThis as unknown as { go?: unknown }
  const { fetch } = globalThis
  const src = 'a'.repeat(64) + '.png'
  let catalogs = 0
  let indexes = 0
  host.go = {
    functions: {
      FunctionInterface: {
        Execute: () => {
          catalogs++
          const page = (id: number, title: string) => ({ id, title, section: '', category: '.' })
          return Promise.resolve({
            build: 'b',
            categories: [],
            pages: [page(1, 'Uchigatana'), page(2, 'Vagabond')],
          })
        },
      },
    },
  }
  globalThis.fetch = (url) => {
    indexes++
    const name = String(url).includes('/1.json') ? 'Uchigatana' : 'Vagabond'
    return Promise.resolve(Response.json({ images: { [`/${name}.png`]: { src } } }))
  }
  const items = (...names: string[]) =>
    ({ value: names.map((name) => ({ name })) }) as Parameters<typeof useEquipmentArt>[0]
  const settle = () => new Promise((resolve) => setTimeout(resolve, 20))
  try {
    const slots = useEquipmentArt(items('Uchigatana +3', 'Vagabond'))
    const portrait = useEquipmentArt(items('Vagabond'))
    await settle()
    const remounted = useEquipmentArt(items('Uchigatana'))
    await settle()
    if (catalogs !== 1 || indexes !== 2) throw new Error(`Repeated: ${catalogs}, ${indexes}`)
    if (slots.images.value.size !== 2 || portrait.images.value.size !== 1) {
      throw new Error('Mixed results between callers')
    }
    if (!remounted.images.value.get('Uchigatana')?.includes(src)) throw new Error('Lost image')
  } finally {
    globalThis.fetch = fetch
    delete host.go
  }
})
