import { useSetup } from '../../../src/views/composables/useSetup.ts'
import { assistantGuide, opensSetup, pendingStep, saveStep } from '../../../src/views/utils/setup.ts'
import { fileSize } from '../../../src/views/utils/size.ts'

function equal(actual: unknown, expected: unknown) {
  if (JSON.stringify(actual) !== JSON.stringify(expected)) {
    throw Error(`${JSON.stringify(actual)} !== ${JSON.stringify(expected)}`)
  }
}
const host = globalThis as unknown as { go?: unknown }
function bridge(answer: (name: string, args: unknown[]) => Promise<unknown>) {
  const calls: string[] = []
  host.go = {
    functions: {
      FunctionInterface: {
        Execute(name: string, args: unknown[]) {
          calls.push([name, ...args].join(' '))
          return answer(name, args)
        },
      },
    },
  }
  return calls
}

Deno.test('setup opens once, resumes after an import and stays closed when finished', () => {
  let saved: string | null = null
  const storage = { getItem: () => saved, setItem: (_: string, value: string) => void (saved = value) }
  equal([opensSetup(pendingStep(storage), false), opensSetup(pendingStep(storage), true)], [true, false])
  saveStep(1, storage)
  equal([pendingStep(storage), opensSetup(pendingStep(storage), true)], [1, true])
  saveStep('done', storage)
  equal(opensSetup(pendingStep(storage), false), false)
  saved = '99'
  equal(pendingStep(storage), null)
})

Deno.test('guides use the official addresses for each system', () => {
  for (const platform of ['linux', 'windows']) {
    for (const [name, site] of [['codex', 'chatgpt.com'], ['antigravity', 'antigravity.google']]) {
      const guide = assistantGuide(name as 'codex', platform)
      equal(guide.install.includes(`https://${site}/`), true)
      equal(guide.install.includes('.ps1'), platform === 'windows')
      equal(new URL(guide.docs).hostname.endsWith(site), true)
    }
  }
  equal([fileSize(11599276, 'pt'), fileSize(2.1e9, 'en')], ['11,6 MB', '2.1 GB'])
})

Deno.test('installs once, reports failures and ignores a cancelled download', async () => {
  try {
    const { load, install, cancel, state, progress, failure } = useSetup(1)
    let finish: (error?: string) => void = () => {}
    const calls = bridge((name) => {
      if (name === 'setup.state') return Promise.resolve({ launcherSize: 10 })
      if (name === 'setup.progress') return Promise.resolve({ running: true, done: 5, total: 10 })
      if (name === 'setup.cancel') finish('installation cancelled')
      if (name !== 'setup.install_launcher') return Promise.resolve(null)
      return new Promise((resolve, reject) =>
        finish = (error) => error ? reject(error) : resolve(null)
      )
    })
    await load()
    equal(state.value?.launcherSize, 10)
    const first = install()
    await install()
    await new Promise((resolve) => setTimeout(resolve, 20))
    equal(progress.value?.done, 5)
    await cancel()
    await first
    equal([progress.value, failure.value], [undefined, ''])
    const second = install()
    finish('download failed')
    await second
    equal(failure.value, 'download failed')
    equal(calls.filter((call) => call === 'setup.install_launcher').length, 2)
  } finally {
    delete host.go
  }
})

Deno.test('asks for the game folder again after an invalid choice', async () => {
  try {
    const { load, chooseDirectory, state, invalidDirectory, choosing } = useSetup()
    let game = false
    let valid = false
    const calls = bridge((name) => {
      if (name === 'setup.state') return Promise.resolve({ game })
      return valid ? Promise.resolve({ status: 'idle' }) : Promise.reject('not found')
    })
    await load()
    await chooseDirectory()
    equal([state.value?.game, invalidDirectory.value], [false, true])
    valid = game = true
    await Promise.all([chooseDirectory(), chooseDirectory()])
    equal([state.value?.game, invalidDirectory.value, choosing.value], [true, false, false])
    equal(calls.filter((call) => call === 'game.choose_directory').length, 2)
  } finally {
    delete host.go
  }
})

Deno.test('checks an assistant and treats an error as a failure', async () => {
  try {
    const { check, checks } = useSetup()
    const calls = bridge(() => Promise.resolve({ status: 'ready' }))
    await Promise.all([check('codex'), check('codex')])
    equal([calls, checks.codex], [['setup.check_assistant codex'], { status: 'ready' }])
    bridge(() => Promise.reject('broken'))
    await check('antigravity')
    equal(checks.antigravity, { status: 'failed' })
  } finally {
    delete host.go
  }
})
