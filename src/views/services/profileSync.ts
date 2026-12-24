import { onSaveUpdated } from './bridge.ts'
import { fetchProfile } from './character.ts'
import type { Profile, Snapshot } from '../types/character.ts'

export function syncProfile(
  initialSlot: number | undefined,
  publish: (snapshot: Snapshot, profile?: Profile) => void,
  failed: () => void,
) {
  let selected = initialSlot
  let running = false
  let pending = false
  let stopped = false

  async function refresh() {
    if (stopped) return
    if (running) {
      pending = true
      return
    }
    running = true
    do {
      pending = false
      try {
        const snapshot = await fetchProfile(selected)
        if (stopped || pending) continue
        const profile = snapshot.selected
        selected = profile?.profile.slot
        publish(snapshot, profile)
      } catch {
        if (!stopped && !pending) failed()
      }
    } while (pending && !stopped)
    running = false
  }

  const unsubscribe = onSaveUpdated(refresh)
  void refresh()
  return {
    select(slot: number) {
      selected = slot
      return refresh()
    },
    stop() {
      stopped = true
      unsubscribe?.()
    },
  }
}
