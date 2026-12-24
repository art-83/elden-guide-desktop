export type Assistant = 'codex' | 'antigravity'
export type AssistantCheck = {
  status: 'ready' | 'missing' | 'signed_out' | 'failed'
  version?: string
}
export type SetupState = {
  platform: string
  beacons: boolean
  launcher: boolean
  game: boolean
  launcherSize: number
  audio: boolean
}
export type SetupProgress = { running: boolean; done: number; total: number }
