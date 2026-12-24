<script setup lang="ts">
import { LocateFixed, Search } from '@lucide/vue'
import type { Atlas } from '../types/atlas'
import type { Language } from '../types/wiki'

const props = defineProps<{ language: Language; atlas?: Atlas; slot: string }>()
const query = defineModel<string>('query', { required: true })
const emit = defineEmits<{ filter: []; locate: [slot: string] }>()
const t = (pt: string, en: string) => props.language === 'pt' ? pt : en
const supported = (slot: number) => props.atlas?.positions?.some((p) => p.slot === slot)
</script>
<template>
  <div
    class="atlas-search"><Search/><input v-model="query" :placeholder="t('Buscar no mapa','Search this map')" @input="emit('filter')"/></div>
  <section v-if="atlas" class="atlas-characters">
    <h3>{{ t('Personagens do save', 'Saved characters') }}</h3>
    <small
      v-if="!atlas.characters?.length">{{ t('Nenhum personagem disponível.', 'No saved characters available.') }}</small>
    <button v-for="c in atlas.characters" :key="c.slot"
      :aria-pressed="slot===String(c.slot)" @click="emit('locate',String(c.slot))">
      <span>{{ c.name }} · {{ t('Nv.', 'Lv.') }} {{ c.level }}
        <small v-if="c.place[language]">{{ c.place[language] }}</small>
        <small v-if="!supported(c.slot)">{{ t('Sem posição neste mapa', 'Position unavailable on this map') }}</small>
      </span>
      <LocateFixed v-if="supported(c.slot)" />
    </button>
  </section>
</template>
