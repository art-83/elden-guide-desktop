<script setup lang="ts">
import { ref, watch } from 'vue'
import type { Language } from '../types/wiki'
import { tooltipPosition } from '../utils/equipmentTooltip'

const props = defineProps<{
  anchor: HTMLElement
  title: string
  caption: string
  image?: string
  /** The text is read again when the pages or the language change. */
  pages: unknown
  language: Language
  describe: () => Promise<string>
}>()
const node = ref<HTMLElement>()
const description = ref('')
watch([() => props.anchor, () => props.pages, () => props.language], (_, __, cleanup) => {
  description.value = ''
  let cancelled = false
  const timer = setTimeout(async () => {
    const text = await props.describe()
    if (!cancelled) description.value = text
  }, 100)
  cleanup(() => {
    cancelled = true
    clearTimeout(timer)
  })
}, { immediate: true })
watch([() => props.anchor, node], ([anchor, node], _, cleanup) => {
  if (!node) return
  const position = () =>
    Object.assign(
      node.style,
      tooltipPosition(
        anchor.getBoundingClientRect(),
        node.offsetWidth,
        node.offsetHeight,
        innerWidth,
        innerHeight,
      ),
    )
  const observer = new ResizeObserver(position)
  observer.observe(node)
  position()
  window.addEventListener('resize', position)
  cleanup(() => {
    observer.disconnect()
    window.removeEventListener('resize', position)
  })
}, { flush: 'post' })
</script>
<template>
  <Teleport to="body">
    <div ref="node" role="tooltip" class="atlas-tooltip gear-tooltip">
      <img v-if="image" :src="image" alt="" />
      <small>{{ caption }}</small>
      <h3>{{ title }}</h3>
      <p v-if="description">{{ description }}</p>
    </div>
  </Teleport>
</template>
