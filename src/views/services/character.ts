import { execute } from './bridge.ts'
import type { Snapshot } from '../types/character.ts'

export const fetchProfile = (slot?: number) =>
  execute<Snapshot>('character.profile', slot === undefined ? [] : [{ slot }])
