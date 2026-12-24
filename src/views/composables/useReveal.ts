import { onScopeDispose, ref } from 'vue'

/** Stay visible briefly after the pointer leaves, so it can cross the gap to a control. */
export function useReveal(delay = 400) {
  const revealed = ref(false)
  let timer: ReturnType<typeof setTimeout> | undefined
  function reveal() {
    clearTimeout(timer)
    revealed.value = true
  }
  function conceal() {
    clearTimeout(timer)
    timer = setTimeout(() => revealed.value = false, delay)
  }
  onScopeDispose(() => clearTimeout(timer))
  return { revealed, reveal, conceal }
}
