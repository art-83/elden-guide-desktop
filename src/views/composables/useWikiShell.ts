import { onMounted, onUnmounted, type Ref, ref } from 'vue'
export function useWikiShell(query: Ref<string>) {
  const compact = globalThis.matchMedia('(max-width: 740px)')
  const sidebar = ref(!compact.matches)
  function resizeSidebar() {
    sidebar.value = !compact.matches
  }
  const input = ref<HTMLInputElement>()
  const content = ref<HTMLElement>()
  function keys(e: KeyboardEvent) {
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
      e.preventDefault()
      input.value?.focus()
      input.value?.select()
    }
    if (e.key === 'Escape') {
      query.value = ''
      input.value?.blur()
      if (innerWidth <= 740) sidebar.value = false
    }
  }
  onMounted(() => {
    compact.addEventListener('change', resizeSidebar)
    globalThis.addEventListener('keydown', keys)
  })
  onUnmounted(() => {
    compact.removeEventListener('change', resizeSidebar)
    globalThis.removeEventListener('keydown', keys)
  })

  return { input, sidebar, content }
}
