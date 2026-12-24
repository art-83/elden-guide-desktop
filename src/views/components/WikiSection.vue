<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { fetchImageIndex } from '../services/wiki'
import { populateGallery } from '../utils/wiki/layout/gallery'
import { X } from '@lucide/vue'
import { formatDialogue } from '../utils/wiki/localization/dialogue'
import { repairEquipmentNumbers } from '../utils/wiki/localization/equipmentNumbers'
import { editArticle } from '../utils/wiki/localization/editorial'
import { reveal } from '../utils/wiki/layout/articleLayout'
import { formatTables } from '../utils/wiki/layout/weaponTables'
import type { Article } from '../types/wiki'
import { localImage, type WikiImage } from '../utils/wiki/images'

const props = defineProps<{ article: Article }>()
const emit = defineEmits<{ navigate: [pageId: number, section: string, mapTarget?: string] }>()
const body = ref<HTMLElement>()
const anchors = new Map<string, HTMLElement>()
function jump(id: string) {
  const target = anchors.get(id)
  if (!target) return
  reveal(target)
  if (id === props.article.sections[0].section) body.value?.closest('main')?.scrollTo(0, 0)
  else {
    const panel = target.closest('.article-panel')
    const bar = panel?.parentElement?.querySelector(':scope > .article-tabs')
    const dest = panel && (panel === target || panel.querySelector('[id]') === target)
      ? bar ?? target
      : target
    dest.scrollIntoView({ block: 'start' })
  }
}
function active(top: number) {
  let current = props.article.sections[0].section
  for (const [id, node] of anchors) {
    if (!node.getClientRects().length) continue
    if (node.getBoundingClientRect().top > top + 75) break
    current = id
  }
  return current
}
defineExpose({ jump, active })
const preview = ref<HTMLDialogElement>()
const selected = ref<WikiImage>()
const controller = new AbortController()

onMounted(async () => {
  if (!body.value) return
  const targets = props.article.mapTargets
  const links = body.value.querySelectorAll<HTMLAnchorElement>('a[href="#p20769-s1"]')
  if (targets?.length === links.length) {
    links.forEach((link, index) => {
      link.dataset.mapTarget = targets[index]
    })
  }
  if (document.documentElement.lang === 'pt') repairEquipmentNumbers(body.value)
  const slot = formatTables(body.value)
  formatDialogue(body.value, props.article.pageId, document.documentElement.lang === 'pt')
  if (document.documentElement.lang === 'pt') editArticle(body.value)
  for (const anchor of body.value.querySelectorAll<HTMLElement>('[id]')) {
    anchors.set(anchor.id, anchor)
  }
  const { pageId, sections } = props.article
  try {
    const index = await fetchImageIndex(pageId, controller.signal) ??
      { revision: props.article.revision, images: {}, sections: {} }
    if (!body.value) return
    populateGallery(body.value, props.article, index, anchors, slot, zoom)
    if (props.article.section !== sections[0].section) jump(props.article.section)
  } catch {
    return
  }
})
onUnmounted(() => controller.abort())

function tClose() {
  return document.documentElement.lang === 'pt' ? 'Fechar' : 'Close'
}
function zoom(image: WikiImage) {
  selected.value = image
  preview.value?.showModal()
}
function fallback() {
  if (selected.value?.large) selected.value = { ...selected.value, large: undefined }
  else preview.value?.close()
}
function navigate(event: MouseEvent) {
  if (!(event.target instanceof Element)) return
  const link = event.target.closest('a[href]')
  if (!link) return
  event.preventDefault()
  const match = /^#(p([1-9]\d*)-s[1-9]\d*)$/.exec(link.getAttribute('href') ?? '')
  if (match) {
    emit('navigate', Number(match[2]), match[1], link.getAttribute('data-map-target') ?? undefined)
  }
}
</script>

<template>
  <article ref="body" class="wiki-section" @click="navigate" v-html="article.html"></article>
  <dialog ref="preview" class="wiki-preview" @click="preview?.close()" @close="selected=undefined">
    <button :aria-label="tClose()" autofocus><X/></button>
    <img v-if="selected" :src="localImage(selected.large) ?? localImage(selected.src)"
      :alt="selected.alt || article.title" @error="fallback" />
  </dialog>
</template>
