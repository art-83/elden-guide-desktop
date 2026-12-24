import { onMounted, onUnmounted, type Ref, ref, shallowRef } from 'vue'
import { syncProfile } from '../services/profileSync.ts'
import type { CharacterSummary, Profile } from '../types/character.ts'
import type { Location } from '../types/wiki.ts'

export function useProfile(current: Ref<Location>) {
  const characters = shallowRef<CharacterSummary[]>([])
  const profile = shallowRef<Profile>()
  const busy = ref(true)
  const failed = ref(false)
  const unavailable = ref(false)
  let sync: ReturnType<typeof syncProfile> | undefined

  onMounted(() => {
    sync = syncProfile(current.value.slot, (snapshot, next) => {
      characters.value = snapshot.characters ?? []
      unavailable.value = snapshot.unavailable
      current.value.slot = next?.profile.slot
      profile.value = next
      failed.value = false
      busy.value = false
    }, () => {
      failed.value = true
      busy.value = false
    })
  })
  onUnmounted(() => sync?.stop())
  return {
    characters,
    profile,
    busy,
    failed,
    unavailable,
    select: (slot: number) => sync?.select(slot),
  }
}
