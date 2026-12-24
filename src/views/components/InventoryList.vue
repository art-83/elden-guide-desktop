<script setup lang="ts">
import { computed, ref, shallowRef, toRef, useId, watch } from 'vue'
import { Archive } from '@lucide/vue'
import { useEquipmentArt } from '../composables/shared/useEquipmentArt'
import { useSaved } from '../composables/useSaved'
import { fetchInventory } from '../services/character'
import type { InventoryItem, Profile } from '../types/character'
import type { Language } from '../types/wiki'
import { inventoryGroups, itemName } from '../utils/inventory'
import Dropdown from './Dropdown.vue'
import ItemTooltip from './ItemTooltip.vue'

const props = defineProps<{ profile: Profile; language: Language }>()
const t = (pt: string, en: string) => props.language === 'pt' ? pt : en
const { data, failed } = useSaved(toRef(props, 'profile'), fetchInventory)
const query = ref('')
const category = ref('')
const items = computed(() => data.value?.items ?? [])
const options = computed(() => [
  { value: '', label: t('Todas as categorias', 'All categories') },
  ...['', 'info'].flatMap((key) => inventoryGroups(items.value, props.language, key))
    .map((group) => ({
      value: group.key,
      label: group.title,
      detail: String(group.items.length),
    })),
])
const selected = computed(() =>
  options.value.some(({ value }) => value === category.value) ? category.value : ''
)
const groups = computed(() =>
  inventoryGroups(items.value, props.language, selected.value, query.value)
)
const { images, summary, refs } = useEquipmentArt(items)
const tip = shallowRef<{ item: InventoryItem; group: string; anchor: HTMLElement }>()
const id = useId()
const image = (item: InventoryItem) => images.value.get(item.name ?? '')
const caption = (item: InventoryItem, group: string) =>
  [
    group,
    item.affinity !== 'Standard' && item.affinity,
    item.place === 'storage' && t('Baú', 'Chest'),
    '×' + item.quantity.toLocaleString(props.language),
  ].filter(Boolean).join(' · ')
function show(event: Event, item: InventoryItem, group: string) {
  tip.value = { item, group, anchor: event.currentTarget as HTMLElement }
}
function close() {
  tip.value = undefined
}
function leave(event: Event) {
  if (tip.value?.anchor === event.currentTarget) close()
}
watch(groups, close)
</script>
<template>
  <p v-if="!data" class="boss-note" :role="failed?'alert':'status'">
    {{failed ? t('Não foi possível consultar o inventário.','Could not read the inventory.') : t('Consultando inventário…','Reading inventory…')}}
  </p>
  <div v-else class="boss-progress">
    <div class="inventory-filters">
      <input v-model="query" type="search" :placeholder="t('Buscar item','Search items')"
        :aria-label="t('Buscar item','Search items')" />
      <Dropdown :model-value="selected" :options="options"
        :label="t('Filtrar por categoria','Filter by category')"
        @update:model-value="category=$event" />
    </div>
    <div :key="selected" class="boss-list" :aria-label="t('Inventário','Inventory')"
      @scroll="close">
      <p v-if="!groups.length">{{ t('Nenhum item encontrado.', 'No items found.') }}</p>
      <section v-for="group in groups" :key="group.key">
        <h3>{{ group.title }} · {{ group.items.length }}</h3>
        <div class="inventory-grid">
          <button v-for="(item,index) in group.items" :key="index" class="gear-slot"
            :aria-label="itemName(item,language)+', '+caption(item,group.title)"
            :aria-describedby="tip?.item===item?id:undefined"
            @mouseenter="show($event,item,group.title)" @mouseleave="leave"
            @focus="show($event,item,group.title)" @blur="leave" @keydown.esc="close">
            <img v-if="image(item)" :src="image(item)" alt="" loading="lazy" />
            <span v-else>{{ itemName(item, language) }}</span>
            <i v-if="item.upgrade">+{{ item.upgrade }}</i>
            <Archive v-if="item.place==='storage'" />
            <b v-if="item.quantity>1">{{ item.quantity.toLocaleString(language) }}</b>
          </button>
        </div>
      </section>
    </div>
    <ItemTooltip v-if="tip" :id="id" :anchor="tip.anchor" :title="itemName(tip.item,language)"
      :caption="caption(tip.item,tip.group)" :image="image(tip.item)" :pages="refs"
      :language="language"
      :describe="()=>summary(tip?.item.name??'',language)" />
  </div>
</template>
