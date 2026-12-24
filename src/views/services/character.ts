import { execute } from './bridge.ts'
import type { BossProgress, Inventory, Snapshot } from '../types/character.ts'

export const fetchProfile = (slot?: number) =>
  execute<Snapshot>('character.profile', slot === undefined ? [] : [{ slot }])

export const fetchBosses = (slot: number) => execute<BossProgress>('bosses.progress', [{ slot }])

export const fetchInventory = (slot: number) => execute<Inventory>('inventory.items', [{ slot }])
