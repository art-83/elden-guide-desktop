<script setup lang="ts">
import { computed, ref } from 'vue'
import { MapPin } from '@lucide/vue'
import { characterOption, startingClass } from '../utils/profile'
import { useEquipmentArt } from '../composables/shared/useEquipmentArt'
import BossProgress from '../components/BossProgress.vue'
import EquipmentSlots from '../components/EquipmentSlots.vue'
import InventoryList from '../components/InventoryList.vue'
import Dropdown from '../components/Dropdown.vue'
import { useWiki } from '../composables/shared/useWiki'
import { useProfile } from '../composables/useProfile'
import type { Profile } from '../types/character'

const { current, t, lang } = useWiki()
const { characters, profile, busy, failed, unavailable, select } = useProfile(current)
const view = ref<'equipment' | 'inventory' | 'bosses'>('equipment')
const origin = computed(() => startingClass(profile.value?.profile.startingClass))
const { images: portraits } = useEquipmentArt(computed(() => origin.value ? [origin.value] : []))
const portrait = computed(() => origin.value && portraits.value.get(origin.value.name))
const place = computed(() =>
  profile.value?.location?.place?.[lang.value] || profile.value?.location?.mapId ||
  t('Localização desconhecida', 'Unknown location')
)
const options = computed(() => characters.value.map((c) => characterOption(c, t('Nível', 'Level'))))
const icon = (key: string) =>
  new URL(`../../../static/icons/attributes/${key}.png`, import.meta.url).href
const stats = computed<Record<keyof Profile['attributes'], string>>(() => ({
  vigor: t('Vitalidade', 'Vigor'),
  mind: t('Mente', 'Mind'),
  endurance: t('Fortitude', 'Endurance'),
  strength: t('Força', 'Strength'),
  dexterity: t('Destreza', 'Dexterity'),
  intelligence: t('Inteligência', 'Intelligence'),
  faith: t('Fé', 'Faith'),
  arcane: t('Arcano', 'Arcane'),
}))
</script>
<template>
  <section class="profile-page">
    <div class="profile-content">
      <div class="profile-actions">
        <Dropdown v-if="options.length" :model-value="String(current.slot??'')" :options="options"
          :disabled="busy"
          :label="t('Selecione um personagem','Select a character')"
          @update:model-value="select(Number($event))" />
      </div>
      <p v-if="busy" role="status">{{ t('Lendo o save…', 'Reading save…') }}</p>
      <p v-else-if="failed && !profile"
        role="alert">{{t('Não foi possível consultar o save. Aguardando nova leitura.','Could not read the save. Waiting for the next update.')}}</p>
      <p v-else-if="!characters.length"
        role="status">{{t('Nenhum personagem encontrado. Aguardando atualização do save.','No characters found. Waiting for a save update.')}}</p>
      <p
        v-else-if="!profile">{{ t('Selecione um personagem para consultar seus dados.', 'Select a character to view their profile.') }}</p>
      <template v-else>
        <p v-if="failed || unavailable || profile.stale"
          role="status">{{t('Save indisponível. Exibindo a última leitura válida.','Save unavailable. Showing the last valid snapshot.')}}</p>
        <div class="profile-columns">
          <section class="er-class-infobox">
            <div class="er-class-header">
              <h1 class="er-class-name"
                :title="profile.profile.name">{{ profile.profile.name }}</h1>
              <div v-if="origin"
                class="er-class-type">{{ t('Classe inicial', 'Starting class') }} · {{ origin[lang] }}</div>
            </div>
            <div class="er-class-image">
              <img v-if="portrait" :src="portrait" :alt="origin?.[lang]" />
              <p class="profile-place" :title="place"><MapPin/><span>{{ place }}</span></p>
            </div>
            <div class="er-class-level">
              <span><img :src="icon('level')" alt=""/>{{ t('Nível', 'Level') }} <b>{{ profile.profile.level }}</b></span>
              <span><img :src="icon('runes')" alt=""/>{{ t('Runas', 'Runes') }} <b>{{ profile.profile.runes.toLocaleString(lang) }}</b></span>
            </div>
            <h2 class="er-class-section-heading">{{ t('Atributos', 'Attributes') }}</h2>
            <dl class="er-class-attribute-grid">
              <div v-for="(name,key) in stats" :key="key" class="er-class-attribute-cell">
                <dt><img :src="icon(key)" alt=""/>{{ name }}</dt>
                <dd>{{ profile.attributes[key] }}</dd>
              </div>
            </dl>
          </section>
          <section class="profile-equipment">
            <h2 class="er-class-section-heading profile-views">
              <button :aria-pressed="view==='equipment'"
                @click="view='equipment'">{{ t('Equipamento', 'Equipment') }}</button>
              <button :aria-pressed="view==='inventory'"
                @click="view='inventory'">{{ t('Inventário', 'Inventory') }}</button>
              <button :aria-pressed="view==='bosses'" @click="view='bosses'">Bosses</button>
            </h2>
            <EquipmentSlots v-if="view==='equipment'" :equipment="profile.equipment"
              :language="lang" />
            <InventoryList v-else-if="view==='inventory'" :profile="profile" :language="lang" />
            <BossProgress v-else :profile="profile" :language="lang" />
          </section>
        </div>
      </template>
    </div>
  </section>
</template>
