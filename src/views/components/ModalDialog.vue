<script setup lang="ts">
import { onMounted, useId, useTemplateRef, watch } from 'vue'
const props = defineProps<{ open: boolean; title: string; locked?: boolean }>()
const emit = defineEmits<{ close: [] }>()
const dialog = useTemplateRef('dialog')
const label = useId()
function sync() {
  if (props.open && !dialog.value?.open) dialog.value?.showModal()
  if (!props.open) dialog.value?.close()
}
function dismiss(event: Event) {
  event.preventDefault()
  if (!props.locked) emit('close')
}
onMounted(sync)
watch(() => props.open, sync, { flush: 'post' })
</script>

<template>
  <dialog ref="dialog" class="modal" :aria-labelledby="label" @cancel="dismiss"
    @keydown.esc="dismiss" @click.self="dismiss">
    <div class="modal-body">
      <h2 :id="label">{{ title }}</h2>
      <slot />
    </div>
  </dialog>
</template>
