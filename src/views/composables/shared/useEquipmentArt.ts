import { type Ref, shallowRef, watch } from 'vue'
import { fetchArticle, fetchCatalog, fetchImageIndex } from '../../services/wiki.ts'
import { artKey, baseName, equipmentArt } from '../../utils/equipmentArt.ts'
import type { Language, Page } from '../../types/wiki.ts'
import { itemSummary } from '../../utils/equipmentTooltip.ts'
import { requestCache } from '../../utils/requestCache.ts'
import type { ImageIndex } from '../../utils/wiki/images.ts'
import type { EquippedItem } from '../../types/character.ts'

type ItemPages = { build: string; pages: Map<string, Page> }

// Every caller shares these for the session. A new wiki build requires a restart.
const catalogs = requestCache<ItemPages>()
const indexes = requestCache<ImageIndex | undefined>()
const summaries = requestCache<string>()

function itemPages() {
  return catalogs('en', async () => {
    const { build, pages } = await fetchCatalog('en')
    return { build, pages: new Map(pages.map((page) => [artKey(page.title), page])) }
  })
}

/** Downloads are shared. The returned images and pages belong to each caller's items. */
export function useEquipmentArt(items: Ref<EquippedItem[]>) {
  const images = shallowRef(new Map<string, string>())
  const refs = shallowRef(new Map<string, Page>())
  let build = ''
  function summary(name: string, language: Language) {
    const page = refs.value.get(artKey(baseName(name)))
    if (!page) return Promise.resolve('')
    return summaries(language + page.id, async () => {
      const article = await fetchArticle(language, build, page.id, page.section)
      const template = document.createElement('template')
      template.innerHTML = article.html.replace(/<br\s*\/?>/gi, ' ')
      const text = template.content
      return itemSummary(
        text.querySelector('blockquote p')?.textContent ?? '',
        Array.from(text.querySelectorAll('p'), (p) => p.textContent ?? ''),
      )
    }).catch(() => '')
  }
  watch(() => JSON.stringify(items.value.map((item) => item.name)), async (_, __, cleanup) => {
    let stale = false
    cleanup(() => stale = true)
    images.value = new Map()
    refs.value = new Map()
    const names = new Set(
      items.value.map((item) => item.name).filter((n): n is string => !!n),
    )
    if (!names.size) return
    const catalog = await itemPages().catch(() => undefined)
    if (!catalog || stale) return
    build = catalog.build
    refs.value = catalog.pages
    const next = new Map<string, string>()
    await Promise.all([...names].map(async (name) => {
      const id = catalog.pages.get(artKey(baseName(name)))?.id
      if (!id) return
      const index = await indexes(id, () => fetchImageIndex(id)).catch(() => undefined)
      const path = equipmentArt(baseName(name), index)
      if (path) next.set(name, path)
    }))
    if (!stale) images.value = next
  }, { immediate: true })
  return { images, summary, refs }
}
