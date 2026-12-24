import { computed, onMounted, onUnmounted, ref, shallowReactive, shallowRef } from 'vue'
import type { Page } from '../types/wiki.ts'
import type { Atlas, Layer, Marker, Point } from '../types/atlas.ts'
import { filteredMarkers, mapDestination, normalizeMarker } from '../utils/atlas.ts'
import { onSaveUpdated } from '../services/bridge.ts'
import { fetchAtlas, fetchMapProgress } from '../services/wiki.ts'
import { useAtlasViewport } from './useAtlasViewport.ts'
export function useAtlas(props: { target?: string; pages: Map<number, Page> }) {
  const data = shallowRef<Atlas>()
  const unavailable = ref(false)
  const layer = ref<Layer>('overland')
  const origin = ref<Point>()
  const slot = ref('')
  const failed = ref(false)
  const selected = ref<Marker>()
  const query = ref(''), filters = ref<Set<string>>()
  const article = (m: Marker) => m.pageId ? props.pages.get(m.pageId) : undefined
  const entries = computed(() =>
    data.value?.markers.map((marker) => ({
      marker,
      key: normalizeMarker(
        marker.title + ' ' + (marker.titlePT ?? '') + ' ' + (article(marker)?.title ?? ''),
      ),
    })) ?? []
  )
  const activeFilters = computed(() =>
    filters.value ?? (query.value.trim() ? undefined : new Set(['Sites of Grace']))
  )
  const results = computed(() =>
    filteredMarkers(entries.value, query.value, activeFilters.value, origin.value, layer.value)
  )
  const view = useAtlasViewport({ data, layer, selected, results })
  const { focus, reset } = view
  function choose(m: Marker) {
    selected.value = m
    focus(m)
  }
  let sequence = 0
  let progressVersion = 0
  function updateOrigin(map: Atlas) {
    if (!map.characters?.some((c) => String(c.slot) === slot.value)) {
      slot.value = map.characters?.length === 1 ? String(map.characters[0].slot) : ''
    }
    const next = map.positions?.find((p) => String(p.slot) === slot.value)
    if (next?.x !== origin.value?.x || next?.y !== origin.value?.y) origin.value = next
  }
  async function updateProgress() {
    const version = ++progressVersion
    const ticket = sequence
    if (!data.value) return
    const changes = await fetchMapProgress(layer.value).catch(() => undefined)
    if (!changes || ticket !== sequence || version !== progressVersion || !data.value) return
    data.value.characters = changes.characters
    data.value.positions = changes.positions
    updateOrigin(data.value)
  }
  async function load(next: Layer, marker?: string) {
    unavailable.value = marker === 'unsupported'

    const version = progressVersion
    const ticket = ++sequence
    layer.value = next
    data.value = undefined
    failed.value = false
    selected.value = undefined
    origin.value = undefined
    slot.value = ''

    reset()
    try {
      const map = await fetchAtlas(next)
      if (ticket !== sequence) return
      data.value = shallowReactive(map)
      updateOrigin(map)
      if (origin.value) focus(origin.value)
      if (version !== progressVersion) void updateProgress()
      if (marker) {
        const match = map.markers.find((m) => m.id === marker)
        if (match) {
          filters.value = new Set([match.category])
          choose(match)
        } else {
          unavailable.value = true
          reset()
        }
      }
    } catch {
      if (ticket === sequence) failed.value = true
    }
  }
  function locate(value: string) {
    selected.value = undefined
    slot.value = value
    const position = data.value?.positions?.find((p) => String(p.slot) === slot.value)
    origin.value = position
    if (position) focus(position)
  }

  let unsubscribe: (() => void) | undefined
  onMounted(() => {
    unsubscribe = onSaveUpdated(updateProgress)
    const dest = mapDestination(props.target)
    load(dest.layer, dest.marker)
  })
  onUnmounted(() => {
    unsubscribe?.()
    sequence++
  })
  return {
    ...view,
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
  }
}
