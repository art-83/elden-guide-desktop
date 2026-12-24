import type { Assistant } from '../types/setup.ts'

export const setupSteps = 4
const key = 'setup-step'

/** An import reloads the page, so an unfinished setup has to continue where it stopped. */
export function pendingStep(storage: Pick<Storage, 'getItem'> = localStorage) {
  const saved = storage.getItem(key)
  if (saved === 'done') return undefined
  const step = Number(saved)
  return saved !== null && Number.isInteger(step) && step >= 0 && step < setupSteps ? step : null
}
export const saveStep = (step: number | 'done', storage: Pick<Storage, 'setItem'> = localStorage) =>
  storage.setItem(key, String(step))

/** Opens by itself when unfinished, or on a first run without a wiki. */
export const opensSetup = (pending: number | null | undefined, wiki: boolean) =>
  typeof pending === 'number' || pending === null && !wiki

type Guide = { name: string; docs: string; install: string; login: string }

/** Commands from the official documentation of each tool. */
export function assistantGuide(assistant: Assistant, platform: string): Guide {
  const windows = platform === 'windows'
  return assistant === 'codex'
    ? {
      name: 'Codex',
      docs: 'https://learn.chatgpt.com/docs/codex/cli',
      install: windows
        ? 'powershell -ExecutionPolicy ByPass -c "irm https://chatgpt.com/codex/install.ps1 | iex"'
        : 'curl -fsSL https://chatgpt.com/codex/install.sh | sh',
      login: 'codex login',
    }
    : {
      name: 'Antigravity',
      docs: 'https://antigravity.google/docs/cli/install',
      install: windows
        ? 'irm https://antigravity.google/cli/install.ps1 | iex'
        : 'curl -fsSL https://antigravity.google/cli/install.sh | bash',
      login: 'agy login',
    }
}
