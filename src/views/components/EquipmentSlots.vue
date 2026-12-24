<script setup lang="ts">
import { computed, shallowRef, useId, watch } from 'vue'
import { ArrowUp, FlaskConical, Gem, Package, Shield, Shirt, Swords } from '@lucide/vue'
import type { Profile } from '../types/character'
import type { Language } from '../types/wiki'
import { useEquipmentArt } from '../composables/shared/useEquipmentArt'
import { equipmentSlots, type GearSlot } from '../utils/equipmentSlots'
import { equipmentNames } from '../utils/profile'
import ItemTooltip from './ItemTooltip.vue'

const props = defineProps<{ equipment: Profile['equipment']; language: Language }>()
const t = (pt: string, en: string) => props.language === 'pt' ? pt : en
const groups = computed(() => equipmentSlots(props.equipment))
const items = computed(() =>
  groups.value.flatMap(({ slots }) => slots.flatMap(({ item }) => item ? [item] : []))
)
const { images: art, summary, refs } = useEquipmentArt(items)
const tip = shallowRef<{ slot: GearSlot; anchor: HTMLElement }>()
const id = useId()
function show(event: Event, slot: GearSlot) {
  tip.value = { slot, anchor: event.currentTarget as HTMLElement }
}
function close() {
  tip.value = undefined
}
function leave(event: Event) {
  if (tip.value?.anchor === event.currentTarget) close()
}
watch(() => props.equipment, close)
const icons = {
  rightHand: Swords,
  leftHand: Shield,
  arrows: ArrowUp,
  bolts: ArrowUp,
  armor: Shirt,
  talismans: Gem,
  quickItems: FlaskConical,
  pouch: Package,
}
const titles = computed(() => ({
  rightHand: t('Mão direita', 'Right hand'),
  leftHand: t('Mão esquerda', 'Left hand'),
  arrows: t('Flechas', 'Arrows'),
  bolts: t('Virotes', 'Bolts'),
  armor: t('Armadura', 'Armor'),
  talismans: t('Talismãs', 'Talismans'),
  quickItems: t('Itens rápidos', 'Quick items'),
  pouch: t('Bolsa', 'Pouch'),
}))
</script>
<template>
  <p v-if="!groups.length">{{ t('Equipamento indisponível.', 'Equipment unavailable.') }}</p>
  <template v-else>
    <div class="gear-grid">
      <div v-for="{group,slots} in groups" :key="group" class="gear-group" :class="group">
        <h3>{{ titles[group] }}</h3>
        <div class="gear-slots" :style="{'--columns':group==='pouch'?3:Math.min(slots.length,5)}">
          <template v-for="slot in slots" :key="slot.key">
            <button v-if="slot.item" class="gear-slot"
              :aria-label="equipmentNames([slot.item])"
              :aria-describedby="tip?.slot.key===slot.key?id:undefined"
              @mouseenter="show($event,slot)" @mouseleave="leave" @focus="show($event,slot)"
              @blur="leave" @keydown.esc="close">
              <img v-if="art.get(slot.item.name??'')" :src="art.get(slot.item.name??'')" alt="" />
              <span v-else>{{ slot.item.name || '#' + slot.item.itemId }}</span>
              <b v-if="slot.item.upgrade">+{{ slot.item.upgrade }}</b>
            </button>
            <div v-else class="gear-slot" :title="t('Vazio','Empty')">
              <component :is="icons[group]" aria-hidden="true" />
            </div>
          </template>
        </div>
      </div>
    </div>
    <ItemTooltip v-if="tip?.slot.item" :id="id" :anchor="tip.anchor"
      :title="equipmentNames([tip.slot.item])" :caption="titles[tip.slot.group]"
      :image="art.get(tip.slot.item.name??'')" :pages="refs" :language="language"
      :describe="()=>summary(tip?.slot.item?.name??'',language)" />
  </template>
</template>
