import { onUnmounted, ref, useId } from 'vue'
import { dropdownPosition } from '../utils/dropdown.ts'
export function useDropdown() {
  const id = useId()
  const trigger = ref<HTMLButtonElement>()
  const menu = ref<HTMLElement>()
  const expanded = ref(false)
  const position = ref<ReturnType<typeof dropdownPosition>>()
  let listeners: AbortController | undefined
  function close() {
    listeners?.abort()
    expanded.value = false
  }
  function reposition(event?: Event) {
    if (event && event.target === menu.value) return
    const rect = trigger.value?.getBoundingClientRect()
    if (!rect?.width || rect.bottom < 0 || rect.top > innerHeight) return close()
    position.value = dropdownPosition(rect, innerWidth, innerHeight)
  }
  function show() {
    trigger.value?.focus({ preventScroll: true })
    expanded.value = true
    listeners = new AbortController()
    const opts = { capture: true, signal: listeners.signal }
    globalThis.addEventListener('resize', reposition, opts)
    globalThis.addEventListener('scroll', reposition, opts)
    const outside = (e: Event) => {
      if (!e.composedPath().includes(trigger.value!) && !e.composedPath().includes(menu.value!)) {
        close()
      }
    }
    document.addEventListener('pointerdown', outside, opts)
    document.addEventListener('focusin', outside, opts)
    reposition()
  }
  onUnmounted(close)
  return { trigger, menu, id, position, expanded, show, close }
}
