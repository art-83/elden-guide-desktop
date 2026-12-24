import type { EquippedItem, Profile } from '../types/character.ts'

export type SlotGroup =
  | 'rightHand'
  | 'leftHand'
  | 'arrows'
  | 'bolts'
  | 'armor'
  | 'talismans'
  | 'quickItems'
  | 'pouch'
export type GearSlot = { key: string; group: SlotGroup; item?: EquippedItem }

export function equipmentSlots(equipment: Profile['equipment']) {
  if (!equipment.available) return []
  const { armor } = equipment
  const groups: [SlotGroup, EquippedItem[]][] = [
    ['rightHand', equipment.rightHand],
    ['arrows', equipment.arrows ?? []],
    ['leftHand', equipment.leftHand],
    ['bolts', equipment.bolts ?? []],
    ['armor', [armor.head, armor.chest, armor.arms, armor.legs]],
    ['talismans', equipment.talismans],
    ['quickItems', equipment.quickItems ?? []],
    ['pouch', equipment.pouch ?? []],
  ]
  return groups.filter(([, items]) => items.length).map(([group, items]) => ({
    group,
    slots: items.map((item, i): GearSlot => ({
      key: group + i,
      group,
      item: item.itemId || item.name ? item : undefined,
    })),
  }))
}
