import { computed, ref } from 'vue'
import { conversations } from '../services/conversations.ts'
import type { Conversation, TranscriptLine } from '../types/voice.ts'

export function useConversations() {
  const items = ref<Conversation[]>([])
  const lines = ref<TranscriptLine[]>([])
  const selected = ref('')
  const current = computed(() => items.value.find((i) => i.id === selected.value))
  const mode = ref<'read' | 'rename' | 'delete'>('read')
  const title = ref('')
  const failed = ref(false)
  const busy = ref(false)
  async function run(action: () => Promise<void>) {
    if (busy.value) return
    busy.value = true
    failed.value = false
    try {
      await action()
    } catch {
      failed.value = true
    } finally {
      busy.value = false
    }
  }
  async function read(id: string) {
    mode.value = 'read'
    selected.value = id
    lines.value = []
    if (id) lines.value = (await conversations.read(id)) ?? []
  }
  async function refresh(id = selected.value) {
    items.value = (await conversations.list()) ?? []
    await read(items.value.some((i) => i.id === id) ? id : '')
  }
  function save() {
    const id = selected.value
    void run(async () => {
      if (mode.value === 'delete') {
        await conversations.remove(id)
        await refresh()
      } else if (mode.value === 'rename') {
        await conversations.rename(id, title.value.trim())
        items.value = (await conversations.list()) ?? []
        mode.value = 'read'
      }
    })
  }
  return {
    items,
    lines,
    selected,
    current,
    mode,
    title,
    failed,
    busy,
    run,
    read,
    refresh,
    save,
  }
}
