<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { Check, ChevronDown } from '@lucide/vue'
import { type DropdownOption, optionIndex } from '../utils/dropdown'

import { useDropdown } from '../composables/useDropdown'
const { trigger, menu, id, position, expanded, show: expand, close } = useDropdown()
const props = defineProps<
  { modelValue: string; options: DropdownOption[]; label: string; disabled?: boolean }
>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const current = computed(() => props.options.findIndex((o) => o.value === props.modelValue))
const active = ref(-1)
let prefix = '', lastKey = 0
function reveal() {
  nextTick(() => menu.value?.children[active.value]?.scrollIntoView({ block: 'nearest' }))
}
function show() {
  if (!props.options.length || props.disabled) return
  prefix = ''
  expand()
  active.value = Math.max(0, current.value)
  reveal()
}
function choose(index: number) {
  const item = props.options[index]
  close()
  trigger.value?.focus({ preventScroll: true })
  if (item && item.value !== props.modelValue) emit('update:modelValue', item.value)
}
function keyboard(event: KeyboardEvent) {
  if (event.ctrlKey || event.metaKey || event.altKey) return
  const key = event.key
  if (key === 'Tab') return close()
  if (key === 'Escape' && expanded.value) {
    event.preventDefault()
    event.stopPropagation()
    return close()
  }
  if (key === 'Enter' || key === ' ') {
    event.preventDefault()
    if (!event.repeat) expanded.value ? choose(active.value) : show()
    return
  }
  if (!['ArrowUp', 'ArrowDown', 'Home', 'End'].includes(key) && key.length !== 1) return
  event.preventDefault()
  if (!expanded.value) show()
  if (key.length === 1) {
    prefix = (event.timeStamp - lastKey < 700 ? prefix : '') + key
    lastKey = event.timeStamp
  } else prefix = ''
  active.value = optionIndex(props.options, active.value, key, prefix)
  reveal()
}
watch([
  () => props.disabled,
  () => props.modelValue,
  () => JSON.stringify(props.options.map((item) => item.value)),
], close)
</script>
<template>
  <button ref="trigger" class="dropdown-trigger" type="button" role="combobox"
    :disabled="disabled||!options.length" :aria-label="label" aria-haspopup="listbox"
    :aria-expanded="expanded" :aria-controls="expanded?id:undefined"
    :aria-activedescendant="expanded?id+'-'+active:undefined"
    @keydown="keyboard" @click="expanded?close():show()" @blur="close">
    <slot/><span :title="options[current]?.label">{{ options[current]?.label || label }}</span>
    <small v-if="options[current]?.detail" class="dropdown-detail">{{ options[current].detail }}</small>
    <ChevronDown aria-hidden="true"/>
  </button>
  <Teleport to="body">
    <div v-if="expanded" :id="id" ref="menu" role="listbox" class="dropdown-menu"
      :aria-label="label" :style="position" @mousedown.prevent>
      <div v-for="(item,index) in options" :id="id+'-'+index" :key="item.value" role="option"
        :aria-selected="current===index" :class="{highlighted:active===index}"
        @pointermove="active=index" @click="choose(index)">
        <span :title="item.label">{{ item.label }}</span>
        <small v-if="item.detail" class="dropdown-detail">{{ item.detail }}</small>
        <Check v-if="current===index" aria-hidden="true" />
      </div>
    </div>
  </Teleport>
</template>
