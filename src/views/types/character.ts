import type { Language } from './wiki.ts'

export type CharacterSummary = { slot: number; name: string; level: number }
export type Snapshot = {
  characters: CharacterSummary[] | null
  unavailable: boolean
  selected?: Profile
}
export type Boss = { title: string; translation?: string; dlc: boolean }
export type BossStatus = 'defeated' | 'pending' | 'unknown'
export type BossProgress = Record<BossStatus, Boss[]> & { slot: number; ngCycle: number }
export type InventoryItem = {
  itemId: number
  name?: string
  translation?: string
  category?: string
  upgrade?: number
  affinity?: string
  quantity: number
  place: 'inventory' | 'key' | 'storage'
}
export type Inventory = { slot: number; items: InventoryItem[] }
export type EquippedItem = {
  itemId?: number
  baseId?: number
  active?: boolean
  category?: string
  name?: string
  affinity?: string
  upgrade?: number
}
export type Profile = {
  profile: CharacterSummary & {
    runes: number
    classId?: number
    startingClass?: string
    gender?: number
  }
  location?: { place?: Record<Language, string>; mapId: string }
  attributes: Record<
    'vigor' | 'mind' | 'endurance' | 'strength' | 'dexterity' | 'intelligence' | 'faith' | 'arcane',
    number
  >
  equipment: {
    available: boolean
    rightHand: EquippedItem[]
    arrows?: EquippedItem[]
    bolts?: EquippedItem[]
    leftHand: EquippedItem[]
    armor: Record<'head' | 'chest' | 'arms' | 'legs', EquippedItem>
    talismans: EquippedItem[]
    quickItems?: EquippedItem[]
    pouch?: EquippedItem[]
  }
  stale: boolean
  updatedAt: string
}
