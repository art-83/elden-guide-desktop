<script setup lang="ts">
import { computed } from 'vue'
import type { Layer, Marker, Point } from '../types/atlas'
import type { Language } from '../types/wiki'
import { categories, distance, progressLabel } from '../utils/atlas'
import { localImage } from '../utils/wiki/images'

const props = withDefaults(
  defineProps<
    {
      completed?: boolean | null
      marker: Marker
      language: Language
      layer: Layer
      origin?: Point
      preview?: boolean
    }
  >(),
  { completed: null },
)
const pt = computed(() => props.language === 'pt')
const description = computed(() =>
  pt.value && props.marker.descriptionPT || props.marker.description
)
const range = computed(() => {
  if (!props.origin) return ''
  const units = props.layer === 'overland' ? (pt.value ? ' un.' : ' units') : ' px'
  return '≈ ' + Math.round(distance(props.marker, props.origin, props.layer)) + units
})
</script>
<template>
  <div class="marker-details">
    <img v-if="preview" :src="localImage(marker.photo || marker.icon)" alt="" />
    <small>{{ pt ? categories[marker.category] ?? marker.category : marker.category }} {{ range }}</small>
    <h3>{{ pt && marker.titlePT || marker.title }}</h3>
    <small
      v-if="marker.eventKind">{{ progressLabel(marker.eventKind, completed, language) }}</small>
    <img v-if="!preview && marker.photo" :src="localImage(marker.photo)" alt="" />
    <p v-if="description">{{ description }}</p>
  </div>
</template>
