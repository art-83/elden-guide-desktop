import { ref, shallowRef } from 'vue'
import {
  activateEdition,
  fetchEditions,
  fetchInstallProgress,
  installWiki,
  removeEdition,
  type WikiSource,
} from '../services/wiki.ts'
import type { Edition, InstallProgress } from '../types/wiki.ts'

/** Reloads after a change because every page and shared cache belongs to one build. */
export function useWikiLibrary(reload = () => location.reload(), interval = 200) {
  const editions = shallowRef<Edition[]>([])
  const busy = ref(false)
  const failure = ref('')
  const progress = shallowRef<InstallProgress>()

  async function change(action: () => Promise<boolean>) {
    if (busy.value) return
    busy.value = true
    failure.value = ''
    try {
      if (await action()) reload()
    } catch (e) {
      failure.value = e instanceof Error ? e.message : String(e)
    } finally {
      busy.value = false
    }
  }
  /** Follows the import until it ends. Success keeps the last state because the page reloads. */
  async function follow(source: WikiSource) {
    let running = true
    const poll = async () => {
      const state = await fetchInstallProgress().catch(() => undefined)
      if (!running) return
      if (state?.stage) progress.value = state
      timer = setTimeout(poll, interval)
    }
    let timer = setTimeout(poll, interval)
    try {
      const installed = !!(await installWiki(source)).build
      if (!installed) progress.value = undefined
      return installed
    } catch (e) {
      progress.value = undefined
      throw e
    } finally {
      running = false
      clearTimeout(timer)
    }
  }
  return {
    editions,
    progress,
    busy,
    failure,
    load: () =>
      change(async () => {
        editions.value = await fetchEditions()
        return false
      }),
    remove: (id: string) =>
      change(async () => {
        const current = editions.value.some((e) => e.id === id && e.current)
        await removeEdition(id)
        if (current) return true
        editions.value = await fetchEditions()
        return false
      }),
    install: (source: WikiSource) => change(() => follow(source)),
    activate: (id: string) =>
      change(async () => {
        await activateEdition(id)
        return true
      }),
  }
}
