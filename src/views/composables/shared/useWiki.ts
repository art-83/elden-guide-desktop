import { useWikiShell } from '../useWikiShell.ts'
import {
  computed,
  inject,
  type InjectionKey,
  nextTick,
  onMounted,
  onUnmounted,
  provide,
  ref,
  shallowRef,
} from 'vue'
import type { Article, Language, Location } from '../../types/wiki.ts'
import type WikiSection from '../../components/WikiSection.vue'
import { indexCatalog } from '../../utils/wiki/catalog.ts'
import { formatArticle } from '../../utils/wiki/article.ts'
import { fetchArticle, fetchCatalog } from '../../services/wiki.ts'
import { useCatalog } from '../useCatalog.ts'
import { useFavorites } from '../useFavorites.ts'
function createWiki() {
  const lang = ref<Language>(localStorage.getItem('language') === 'en' ? 'en' : 'pt')
  const t = (pt: string, en: string) => (lang.value === 'pt' ? pt : en)
  const home = computed(() => t('Início', 'Home'))
  const favorites = computed(() => t('Favoritos', 'Favorites'))
  const build = ref('')
  const article = shallowRef<Article>()
  const reader = ref<InstanceType<typeof WikiSection>>()
  const activeSection = ref('')
  const sectionOptions = computed(() =>
    article.value?.sections.map((s) => ({ value: s.section, label: s.title })) ?? []
  )
  function track() {
    if (!reader.value || !content.value) return
    activeSection.value = reader.value.active(content.value.getBoundingClientRect().top)
  }
  const loading = ref(true),
    error = ref('')
  const history = ref<Location[]>([{}])
  const cursor = ref(0)
  const current = computed(() => history.value[cursor.value])
  const { stars, favorite } = useFavorites()
  const catalogState = useCatalog(lang, current, stars)
  const { tree, page, crumbs, expanded, query, results } = catalogState
  const { input, sidebar, content } = useWikiShell(query)
  let sequence = 0
  async function render(reload = false) {
    const ticket = ++sequence
    const language = lang.value
    query.value = ''
    if (!reload && article.value && article.value.pageId === current.value.id && reader.value) {
      activeSection.value = current.value.section ?? article.value.sections[0].section
      reader.value.jump(activeSection.value)
      return
    }
    loading.value = true
    error.value = ''
    article.value = undefined
    if (innerWidth <= 740) sidebar.value = false
    document.documentElement.lang = language
    try {
      if (
        current.value.melina ||
        (current.value.profile || current.value.library || current.value.setup) && !reload
      ) {
        return
      }
      if (reload || !build.value) {
        const catalog = await fetchCatalog(language)
        if (ticket !== sequence) return
        tree.value = indexCatalog(catalog, language)
        build.value = catalog.build
      }
      for (const c of crumbs.value) expanded.value.add(c.path)
      if (current.value.id) {
        if (!page.value) throw new Error('page')
        const result = await fetchArticle(
          language,
          build.value,
          page.value.id,
          current.value.section ?? page.value.section,
        )
        if (ticket === sequence) {
          article.value = formatArticle(result, language)
          activeSection.value = result.section
        }
      }
    } catch (e) {
      if (ticket === sequence) {
        error.value = e instanceof Error && e.message === 'Wails'
          ? t(
            'Abra o aplicativo com make dev para acessar a wiki local.',
            'Run make dev to access the local wiki.',
          )
          : !build.value
          ? t(
            'Nenhuma wiki disponível. Importe um arquivo ou uma pasta em Gerenciar wikis.',
            'No wiki available. Import a file or a folder in Manage wikis.',
          )
          : t('Seção indisponível nesta edição.', 'Section unavailable in this edition.')
      }
    } finally {
      if (ticket === sequence) {
        loading.value = false
        await nextTick()
        content.value?.scrollTo(0, 0)
        if (article.value) reader.value?.jump(activeSection.value)
        if (page.value?.id !== 20769) {
          document.querySelector('.section-list .active')?.scrollIntoView({ block: 'nearest' })
        }
        document.querySelector('.tree .active')?.scrollIntoView({ block: 'nearest' })
      }
    }
  }
  function go(target: Location) {
    history.value.splice(cursor.value + 1)
    history.value.push(target)
    cursor.value++
    render()
  }
  function move(delta: number) {
    cursor.value += delta
    render()
  }
  function open(id: number, section?: string, mapTarget?: string) {
    go({ id, section, mapTarget })
  }
  function change() {
    if (article.value) current.value.section = activeSection.value
    lang.value = lang.value === 'pt' ? 'en' : 'pt'
    localStorage.setItem('language', lang.value)
    build.value = ''
    render(true)
  }
  function search() {
    if (!query.value.trim()) return
    if (results.value.length === 1) open(results.value[0].id)
    else go({ search: query.value.trim() })
    input.value?.blur()
  }
  onMounted(() => render(true))
  onUnmounted(() => {
    sequence++
  })
  return {
    ...catalogState,
    lang,
    t,
    home,
    favorites,
    build,
    article,
    reader,
    activeSection,
    sectionOptions,
    track,
    loading,
    error,
    sidebar,
    input,
    content,
    history,
    cursor,
    current,
    stars,
    favorite,
    render,
    go,
    move,
    open,
    change,
    search,
  }
}
const wikiKey: InjectionKey<ReturnType<typeof createWiki>> = Symbol('wiki')
export function provideWiki() {
  const state = createWiki()
  provide(wikiKey, state)
  return state
}
export function useWiki() {
  const state = inject(wikiKey)
  if (!state) throw new Error('Missing wiki provider')
  return state
}
