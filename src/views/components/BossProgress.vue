<script setup lang="ts">
import { computed, ref, toRef } from 'vue'
import { useSaved } from '../composables/useSaved'
import { fetchBosses } from '../services/character'
import type { BossStatus, Profile } from '../types/character'
import type { Language } from '../types/wiki'
import { bossGroups } from '../utils/profile'

const props = defineProps<{ profile: Profile; language: Language }>()
const t = (pt: string, en: string) => props.language === 'pt' ? pt : en
const { data: progress, failed } = useSaved(toRef(props, 'profile'), fetchBosses)
const status = ref<BossStatus>('defeated')
const labels = computed<Record<BossStatus, string>>(() => ({
  defeated: t('Derrotados', 'Defeated'),
  pending: t('Pendentes', 'Pending'),
  unknown: t('Sem informação', 'Unknown'),
}))
const statuses = computed(() =>
  (['defeated', 'pending', 'unknown'] as const).filter((key) =>
    key !== 'unknown' || progress.value?.unknown.length
  )
)
const shown = computed(() => statuses.value.includes(status.value) ? status.value : 'defeated')
const total = computed(() =>
  progress.value
    ? progress.value.defeated.length + progress.value.pending.length + progress.value.unknown.length
    : 0
)
const groups = computed(() =>
  progress.value ? bossGroups(progress.value[shown.value], props.language) : []
)
</script>
<template>
  <p v-if="!progress" class="boss-note" :role="failed?'alert':'status'">
    {{failed ? t('Não foi possível consultar os bosses. Confira se há uma wiki com mapa em uso.','Could not read the bosses. Check that a wiki with map data is in use.') : t('Consultando bosses…','Reading bosses…')}}
  </p>
  <div v-else class="boss-progress">
    <div class="boss-total">
      <b>{{ progress.defeated.length }}</b> / {{ total }}
      <span v-if="progress.ngCycle">NG+{{ progress.ngCycle }}</span>
      <progress :value="progress.defeated.length" :max="total"
        :aria-label="t('Bosses derrotados','Defeated bosses')"></progress>
    </div>
    <div class="boss-filters" role="group" :aria-label="t('Filtrar bosses','Filter bosses')">
      <button v-for="key in statuses" :key="key" :aria-pressed="shown===key"
        @click="status=key">{{ labels[key] }} <b>{{ progress[key].length }}</b></button>
    </div>
    <div :key="shown" class="boss-list" tabindex="0" :aria-label="labels[shown]">
      <p v-if="!groups.length">{{ t('Nenhum boss nesta lista.', 'No bosses in this list.') }}</p>
      <section v-for="group in groups" :key="String(group.dlc)">
        <h3>{{ group.dlc ? 'Shadow of the Erdtree' : t('Jogo base', 'Base game') }} · {{ group.names.length }}</h3>
        <ul>
          <li v-for="(name,index) in group.names" :key="index">{{ name }}</li>
        </ul>
      </section>
    </div>
  </div>
</template>
