<script setup lang="ts">
import { watch } from 'vue'
import AtlasCategories from './AtlasCategories.vue'
import { useMarkerTooltip } from '../composables/useMarkerTooltip'
import { useAtlas } from '../composables/useAtlas'
import MarkerDetails from './MarkerDetails.vue'
import type { Layer, Marker } from '../types/atlas'
import AtlasFilters from './AtlasFilters.vue'
import { BookOpen, LocateFixed, MapPin, Maximize, Minus, Plus, X } from '@lucide/vue'
import { type Language, type Page } from '../types/wiki'
import { localImage } from '../utils/wiki/images'
const props = defineProps<{ target?: string; language: Language; pages: Map<number, Page> }>()
const emit = defineEmits<{ open: [id: number] }>()
const t = (pt: string, en: string) => props.language === 'pt' ? pt : en
const layers: Layer[] = ['overland', 'underground', 'ashen']
const labels = {
  overland: t('Superfície', 'Overland'),
  underground: t('Subterrâneo', 'Underground'),
  ashen: t('Capital das Cinzas', 'Ashen Capital'),
}

const {
  shift,
  base,
  pinStyle,
  artwork,
  viewport,
  size,
  coords,
  visible,
  reset,
  focus,
  zoom,
  down,
  move,
  release,
  data,
  layer,
  unavailable,
  origin,
  slot,
  failed,
  selected,
  query,
  filters,
  article,
  results,
  choose,
  load,
  locate,
} = useAtlas(props)
const { tooltip, showTooltip, hideTooltip } = useMarkerTooltip(viewport)
watch([shift, size, results, layer], hideTooltip)
const status = (m: Marker) =>
  data.value?.characters?.find((c) => String(c.slot) === slot.value)?.status?.[m.id]
const label = (m: Marker) => t(m.titlePT || m.title, m.title)
</script>
<template>
  <div class="atlas">
    <div class="atlas-layers">
      <button v-for="id in layers" :key="id" :aria-pressed="layer===id"
        @click="load(id)">{{ labels[id] }}</button>
    </div>
    <div class="atlas-body">
      <div ref="viewport" class="atlas-canvas"
        @wheel.prevent="zoom($event.deltaY<0?1.25:.8,$event)" @pointerdown="down"
        @pointermove="move" @lostpointercapture="release">
        <div class="atlas-plane" :style="coords({x:0,y:0})">
          <img v-if="artwork" class="atlas-art" :src="artwork" alt="" draggable="false"
            :style="{width:size+'px'}" @error="failed=true" />
        </div>
        <div class="atlas-plane" :style="shift">
          <button v-for="m in visible" :key="m.id" class="atlas-pin"
            :class="{chosen:selected?.id===m.id}"
            v-memo="[m,size,base,selected?.id===m.id,language]"
            :style="pinStyle(m)" :aria-label="label(m)"
            @pointerenter="showTooltip($event,m)" @pointerleave="hideTooltip"
            @focus="showTooltip($event,m)" @blur="hideTooltip" @keydown.esc="hideTooltip"
            @pointerdown.stop
            @click="hideTooltip();choose(m)"><img :src="localImage(m.icon)" alt="" draggable="false"/></button>
          <div v-if="origin" class="atlas-origin"
            :style="pinStyle(origin)">
            <MapPin />
          </div>
        </div>
        <AtlasCategories v-if="data" v-model="filters" :atlas="data" :language="language"
          :searching="!!query.trim()" @update:model-value="selected=undefined" />
        <div v-if="tooltip" role="tooltip" class="atlas-tooltip"
          :style="tooltip.position">
          <MarkerDetails :marker="tooltip.marker" :completed="status(tooltip.marker)"
            :language="language" :origin="origin"
            :layer="layer" preview />
        </div>
        <div class="atlas-tools" @pointerdown.stop>
          <button aria-label="Zoom in" @click="zoom(1.5)"><Plus/></button>
          <button aria-label="Zoom out" @click="zoom(1/1.5)"><Minus/></button>
          <button :title="t('Visão geral','Overview')" @click="reset"><Maximize/></button>
          <button v-if="origin" :title="t('Centralizar na origem','Center on origin')"
            @click="focus(origin)"><LocateFixed/></button>
        </div>
        <p v-if="failed||!data"
          class="atlas-message">{{failed?t('Esta wiki não tem mapa interativo.','This wiki has no interactive map.'):t('Carregando…','Loading…')}}</p>
        <small class="atlas-credit">Fextralife · Elden Ring</small>
      </div>
      <div class="atlas-panel">
        <small
          v-if="unavailable">{{t('O ponto deste link não está disponível nos mapas da campanha base.','This link has no matching point on the base game maps.')}}</small>
        <AtlasFilters :language="language" :atlas="data" :slot="slot" v-model:query="query"
          @locate="locate"
          @filter="selected=undefined" />
        <small
          v-if="origin">{{ t('Posição aproximada do último save. Distância em linha reta, sem altitude.', 'Estimated last save position. Straight-line distance without elevation.') }}</small>
        <div v-if="selected" class="atlas-info">
          <button class="atlas-close" aria-label="Close" @click="selected=undefined"><X/></button>
          <MarkerDetails :marker="selected" :completed="status(selected)" :language="language"
            :origin="origin" :layer="layer" />
          <button v-if="article(selected)"
            @click="emit('open',selected.pageId!)"><BookOpen/>{{ article(selected)?.title }}</button>
        </div>
      </div>
    </div>
  </div>
</template>
