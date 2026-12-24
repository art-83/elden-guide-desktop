import { computed, type Ref, ref, shallowRef } from 'vue'
import type { Category, Language, Location, Page } from '../types/wiki.ts'
import { findPages, indexCatalog } from '../utils/wiki/catalog.ts'
export function useCatalog(lang: Ref<Language>, current: Ref<Location>, stars: Ref<Set<number>>) {
  const tree = shallowRef(indexCatalog({ categories: [], pages: [], build: '' }, lang.value))
  const expanded = ref(new Set<string>())
  const query = ref('')
  const page = computed(() => tree.value.pages.get(current.value.id ?? 0))
  const path = computed(() => page.value?.category ?? current.value.folder ?? '.')
  const crumbs = computed(() => tree.value.ancestors(path.value))
  const isHome = computed(
    () =>
      path.value === '.' && !current.value.profile && !current.value.melina &&
      !current.value.library && !current.value.setup &&
      !current.value.favorites &&
      !current.value.search && !current.value.id,
  )
  const folders = computed(() => tree.value.children.get(path.value) ?? [])
  const results = computed(() => findPages(tree.value.ordered, query.value))
  const entries = computed(() =>
    current.value.favorites
      ? tree.value.ordered.filter((p) => stars.value.has(p.id))
      : current.value.search
      ? findPages(tree.value.ordered, current.value.search)
      : (tree.value.entries.get(path.value) ?? [])
  )
  const rows = computed(() => {
    const list: { node?: Category; item?: Page; depth: number }[] = []
    function visit(parent: string, depth: number) {
      for (const node of tree.value.children.get(parent) ?? []) {
        list.push({ node, depth })
        if (expanded.value.has(node.path)) visit(node.path, depth + 1)
      }
      for (const item of tree.value.entries.get(parent) ?? []) list.push({ item, depth })
    }
    visit('.', 0)
    return list
  })
  function toggle(folder: string) {
    if (expanded.value.has(folder)) expanded.value.delete(folder)
    else expanded.value.add(folder)
  }
  return {
    tree,
    expanded,
    query,
    page,
    path,
    crumbs,
    isHome,
    folders,
    results,
    entries,
    rows,
    toggle,
  }
}
