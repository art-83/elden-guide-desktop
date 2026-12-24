import { execute } from './bridge.ts'
import type { BossProgress, Snapshot } from '../types/character.ts'

export const fetchProfile = (slot?: number) =>
  execute<Snapshot>('character.profile', slot === undefined ? [] : [{ slot }])

export const fetchBosses = (slot: number) => execute<BossProgress>('bosses.progress', [{ slot }])
