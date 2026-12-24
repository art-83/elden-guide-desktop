/// <reference lib="dom" />
import { useWikiLibrary } from '../../../src/views/composables/useWikiLibrary.ts'

function equal(actual: unknown, expected: unknown) {
  if (actual !== expected) throw new Error(`${actual} !== ${expected}`)
}

const host = globalThis as unknown as { go?: unknown }

function bridge(answer: (name: string) => Promise<unknown>) {
  const calls: unknown[] = []
  host.go = {
    functions: {
      FunctionInterface: {
        Execute(name: string, args: unknown[]) {
          calls.push([name, ...args])
          return answer(name)
        },
      },
    },
  }
  return calls
}

Deno.test('reloads after an import or a switch and ignores repeated clicks', async () => {
  try {
    const calls = bridge((name) => Promise.resolve(name === 'wiki.install' ? { build: 'x' } : null))
    let reloads = 0
    const { install, activate, busy } = useWikiLibrary(() => reloads++)
    const first = install('folder')
    equal(busy.value, true)
    await Promise.all([first, install('file'), activate('a')])
    await activate('b')
    equal(JSON.stringify(calls), '[["wiki.install","folder"],["wiki.activate","b"]]')
    equal(reloads, 2)
    equal(busy.value, false)
  } finally {
    delete host.go
  }
})

Deno.test('lists editions and stays on the page when cancelled or rejected', async () => {
  try {
    let reloads = 0
    const { install, load, editions, failure, busy } = useWikiLibrary(() => reloads++)
    bridge(() => Promise.resolve([{ id: 'a' }]))
    await load()
    equal(editions.value[0].id, 'a')
    bridge(() => Promise.reject('incompatible wiki'))
    await install('file')
    equal(failure.value, 'incompatible wiki')
    equal(busy.value, false)
    bridge(() => Promise.resolve({ build: '' }))
    await install('file')
    equal(failure.value, '')
    equal(reloads, 0)
  } finally {
    delete host.go
  }
})

Deno.test('removes an edition and refreshes the list without reloading', async () => {
  try {
    const calls = bridge((name) => Promise.resolve(name === 'wiki.editions' ? [{ id: 'b' }] : null))
    let reloads = 0
    const { remove, editions } = useWikiLibrary(() => reloads++)
    await remove('a')
    equal(JSON.stringify(calls), '[["wiki.remove","a"],["wiki.editions"]]')
    equal(editions.value[0].id, 'b')
    equal(reloads, 0)
  } finally {
    delete host.go
  }
})

Deno.test('reloads after removing the active edition', async () => {
  try {
    bridge((name) => Promise.resolve(name === 'wiki.editions' ? [{ id: 'a', current: true }] : null))
    let reloads = 0
    const { load, remove } = useWikiLibrary(() => reloads++)
    await load()
    await remove('a')
    equal(reloads, 1)
  } finally {
    delete host.go
  }
})

Deno.test('follows the import and clears the progress when it does not finish', async () => {
  try {
    let finish = (_: unknown) => {}
    let polls = 0
    bridge((name) => {
      if (name === 'wiki.install') return new Promise((resolve) => (finish = resolve))
      polls++
      return Promise.resolve(
        polls === 1 ? { stage: '', done: 0, total: 0 } : { stage: 'copying', done: polls, total: 9 },
      )
    })
    let reloads = 0
    const { install, progress } = useWikiLibrary(() => reloads++, 1)
    for (const build of ['', 'x']) {
      const running = install('file')
      while (!progress.value) await new Promise((r) => setTimeout(r, 1))
      equal(progress.value.stage, 'copying')
      finish({ build })
      await running
      equal(!!progress.value, build === 'x')
    }
    equal(reloads, 1)
    const stopped = polls
    await new Promise((r) => setTimeout(r, 10))
    equal(polls, stopped)
  } finally {
    delete host.go
  }
})
