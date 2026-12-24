import { characterName } from './localization/characterNames.ts'
import { editorialTitle } from './localization/editorial.ts'
import type { Catalog, Category, Language, Page } from '../../types/wiki.ts'
export function indexCatalog(data: Catalog, lang: Language) {
  const categories = new Map(
    data.categories.map((c) => [c.path, { ...c, title: c.title.replace(/^\d+ · /, '') }]),
  )
  const pages = new Map(
    data.pages.map((p) =>
      [
        p.id,
        lang === 'pt' ? { ...p, title: editorialTitle(characterName(p.id, p.title)) } : p,
      ] as const
    ),
  )
  const children = new Map<string, Category[]>()
  const entries = new Map<string, Page[]>()
  const counts = new Map<string, number>()
  const ordered = [...pages.values()].sort((a, b) => a.title.localeCompare(b.title, lang))
  function ancestors(path: string) {
    const result: Category[] = []
    let node = categories.get(path)
    while (node && !result.includes(node)) {
      result.unshift(node)
      node = categories.get(node.parent)
    }
    return result
  }
  for (const page of ordered) {
    const list = entries.get(page.category) ?? []
    list.push(page)
    entries.set(page.category, list)
    for (const node of ancestors(page.category)) {
      counts.set(node.path, (counts.get(node.path) ?? 0) + 1)
    }
  }
  for (const node of categories.values()) {
    if (!counts.has(node.path)) continue
    const list = children.get(node.parent) ?? []
    list.push(node)
    children.set(node.parent, list)
  }
  return { categories, pages, children, entries, counts, ancestors, ordered }
}

export function findPages(pages: Page[], query: string) {
  const normalize = (s: string) => s.toLowerCase().normalize('NFD').replace(/\p{M}/gu, '')
  const key = normalize(query.trim())
  if (!key) return []
  return pages.filter((p) => normalize(p.title).includes(key)).sort((a, b) =>
    normalize(a.title).indexOf(key) - normalize(b.title).indexOf(key)
  )
}
