import { reactive, ref, shallowRef } from 'vue'
import {
  cancelSetup,
  checkAssistant,
  fetchSetup,
  fetchSetupProgress,
  installLauncher,
} from '../services/setup.ts'
import { chooseGameDirectory } from '../services/game.ts'
import type { Assistant, AssistantCheck, SetupProgress, SetupState } from '../types/setup.ts'

export function useSetup(interval = 200) {
  const state = shallowRef<SetupState>()
  const progress = shallowRef<SetupProgress>()
  const failure = ref('')
  const cancelled = ref(false)
  const choosing = ref(false)
  const invalidDirectory = ref(false)
  const checks = reactive<Partial<Record<Assistant, AssistantCheck | 'checking'>>>({})

  async function load() {
    state.value = await fetchSetup().catch(() => undefined)
  }
  async function check(name: Assistant) {
    if (checks[name] === 'checking') return
    checks[name] = 'checking'
    checks[name] = await checkAssistant(name).catch(() => ({ status: 'failed' as const }))
  }
  async function install() {
    if (progress.value) return
    failure.value = ''
    cancelled.value = false
    let running = true
    progress.value = { running: true, done: 0, total: state.value?.launcherSize ?? 0 }
    const poll = async () => {
      const next = await fetchSetupProgress().catch(() => undefined)
      if (!running) return
      if (next?.running) progress.value = next
      timer = setTimeout(poll, interval)
    }
    let timer = setTimeout(poll, interval)
    try {
      await installLauncher()
    } catch (e) {
      if (!cancelled.value) failure.value = e instanceof Error ? e.message : String(e)
    } finally {
      running = false
      clearTimeout(timer)
      await load()
      progress.value = undefined
    }
  }
  async function chooseDirectory() {
    if (choosing.value) return
    choosing.value = true
    invalidDirectory.value = false
    try {
      await chooseGameDirectory()
    } catch {
      invalidDirectory.value = true
    } finally {
      await load()
      choosing.value = false
    }
  }
  async function cancel() {
    cancelled.value = true
    await cancelSetup().catch(() => undefined)
  }
  return {
    state,
    progress,
    failure,
    checks,
    choosing,
    invalidDirectory,
    load,
    check,
    install,
    cancel,
    chooseDirectory,
  }
}
