<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronRight } from '@lucide/vue'
import type { Atlas } from '../types/atlas'
import type { Language } from '../types/wiki'
import { categoryGroups } from '../utils/mapCategories'
import { toggleOptions } from '../utils/dropdown'
import { localImage } from '../utils/wiki/images'

const props = defineProps<{ language: Language; atlas: Atlas; searching: boolean }>()
const filters = defineModel<Set<string> | undefined>({ required: true })
const expanded = ref(new Set<string>())
const icons = computed(() => {
  const result = new Map<string, string>()
  for (const marker of props.atlas.markers) {
    if (!result.has(marker.category)) result.set(marker.category, marker.icon)
  }
  return result
})
const available = computed(() => new Set(icons.value.keys()))
const checked = computed(() =>
  filters.value ?? (props.searching ? available.value : new Set(['Sites of Grace']))
)
const groups = computed(() =>
  categoryGroups(available.value, props.language).map((group) => {
    const values = group.options.map((o) => o.value)
    return { ...group, values, count: values.filter((v) => checked.value.has(v)).length }
  })
)
const count = computed(() => groups.value.reduce((total, g) => total + g.count, 0))
function toggle(values: string[]) {
  filters.value = toggleOptions(checked.value, values)
}
</script>
<template>
  <div class="atlas-categories" role="group" :aria-label="language==='pt'?'Categorias':'Categories'"
    @pointerdown.stop @wheel.stop @dblclick.stop>
    <label class="atlas-all">
      <input type="checkbox" :checked="count===available.size" :indeterminate="count>0&&count<available.size" @change="toggle([...available])"/>
      {{ language === 'pt' ? 'Todas as categorias' : 'All categories' }}
    </label>
    <section v-for="group in groups" :key="group.label">
      <div class="atlas-group">
        <input type="checkbox" :aria-label="group.label"
          :checked="group.count===group.values.length"
          :indeterminate="group.count>0&&group.count<group.values.length"
          @change="toggle(group.values)" />
        <button :aria-expanded="expanded.has(group.label)"
          @click="expanded=toggleOptions(expanded,[group.label])">
          {{ group.label }}<small>{{ group.count }}/{{ group.values.length }}</small><ChevronRight/>
        </button>
      </div>
      <template v-if="expanded.has(group.label)">
        <label v-for="option in group.options" :key="option.value">
          <input type="checkbox" :checked="checked.has(option.value)" @change="toggle([option.value])"/>
          <img :src="localImage(icons.get(option.value))" alt=""/>
          {{ option.label }}
        </label>
      </template>
    </section>
  </div>
</template>
