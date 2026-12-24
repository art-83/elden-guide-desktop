import { requestCache } from '../../../src/views/utils/requestCache.ts'

Deno.test('request cache shares pending and finished requests per key', async () => {
  const cached = requestCache<number>()
  let calls = 0
  const load = () => Promise.resolve(++calls)
  const [a, b] = await Promise.all([cached('x', load), cached('x', load)])
  const later = await cached('x', load)
  if (a !== 1 || b !== 1 || later !== 1) throw new Error('Repeated a shared request')
  if (await cached('y', load) !== 2) throw new Error('Mixed keys')
})

Deno.test('request cache retries failures and missing values', async () => {
  const cached = requestCache<number | undefined>()
  await cached('x', () => Promise.reject(new Error('offline'))).then(
    () => {
      throw new Error('Hid a failure')
    },
    () => {},
  )
  if (await cached('x', () => Promise.resolve(undefined)) !== undefined) {
    throw new Error('Kept a failed request')
  }
  if (await cached('x', () => Promise.resolve(3)) !== 3) throw new Error('Kept a missing value')
})
