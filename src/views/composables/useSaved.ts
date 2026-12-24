import { type Ref, ref, shallowRef, watch } from 'vue'
import type { Profile } from '../types/character.ts'

/** Reads again after each save. A failed read keeps the last result of the same character. */
export function useSaved<T extends { slot: number }>(
  profile: Ref<Profile>,
  read: (slot: number) => Promise<T>,
) {
  const data = shallowRef<T>()
  const failed = ref(false)
  watch(() => profile.value, async ({ profile: { slot } }, _, cleanup) => {
    let stale = false
    cleanup(() => stale = true)
    if (data.value?.slot !== slot) data.value = undefined
    try {
      const next = await read(slot)
      if (stale) return
      data.value = next
      failed.value = false
    } catch {
      if (!stale) failed.value = true
    }
  }, { immediate: true })
  return { data, failed }
}
