import { syncProfile } from '../../../src/views/services/profileSync.ts'

Deno.test('profile follows save events, coalesces changes and releases the listener', async () => {
  const host = globalThis as typeof globalThis & {
    go?: unknown
    runtime?: unknown
  }
  let emit: () => Promise<void> = () =>
    Promise.reject(Error('Missing subscription'))
  let removed = false
  let reads = 0
  let fail = false
  const results: (number | undefined)[] = []
  let failures = 0
  const ready = Promise.withResolvers<void>()
  host.runtime = {
    EventsOn(name: string, listener: typeof emit) {
      if (name !== 'save.updated') throw Error(name)
      emit = listener
      return () => {
        removed = true
      }
    },
  }
  host.go = {
    functions: {
      FunctionInterface: {
        Execute(method: string, args: { slot: number }[]) {
          if (method !== 'character.profile') throw Error(method)
          reads++
          if (fail) throw Error('Unavailable')
          return {
            characters: [{ slot: 0 }, { slot: 7 }],
            selected: { profile: { slot: args[0].slot } },
          }
        },
      },
    },
  }
  try {
    const sync = syncProfile(7, (_, profile) => {
      results.push(profile?.profile.slot)
      ready.resolve()
    }, () => {
      failures++
    })
    await ready.promise
    await Promise.all([emit(), emit(), sync.select(0), emit()])
    if (reads !== 3 || results.join() !== '7,0') {
      throw Error('Stale or redundant reads')
    }
    fail = true
    await emit()
    if (failures !== 1 || results.join() !== '7,0') {
      throw Error('Lost last good profile')
    }
    fail = false
    await emit()
    const pending = emit()
    sync.stop()
    await pending
    if (!removed || results.join() !== '7,0,0') {
      throw Error('Invalid selection or cleanup')
    }
  } finally {
    delete host.go
    delete host.runtime
  }
})

import { onSaveUpdated } from '../../../src/views/services/bridge.ts'

Deno.test('save consumers share one Wails subscription until the last release', async () => {
  const host = globalThis as typeof globalThis & { runtime?: unknown }
  let count = 0
  let emit: () => Promise<void> = () => Promise.reject(Error('not subscribed'))
  const received: string[] = []
  host.runtime = {
    EventsOn(_: string, callback: () => Promise<void>) {
      count++
      emit = callback
      return () => {
        received.push('stop')
      }
    },
  }
  try {
    const first = onSaveUpdated(() => {
      received.push('first')
    })
    const second = onSaveUpdated(() => {
      received.push('second')
    })
    await emit()
    first()
    first()
    await emit()
    second()
    if (count !== 1 || received.join() !== 'first,second,second,stop') {
      throw Error('incorrect subscription lifetime')
    }
  } finally {
    delete host.runtime
  }
})
