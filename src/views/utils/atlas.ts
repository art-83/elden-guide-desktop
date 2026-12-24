import type { Atlas, Layer, Marker, Point } from '../types/atlas.ts'
export const categories: Record<string, string> = {
  'Sites of Grace': 'Locais de graça',
  Locations: 'Locais',
  'Summoning Pools': 'Áreas de invocação',
  Waygates: 'Portais',
  Spiritsprings: 'Fontes espirituais',
  Maps: 'Mapas',
  Weapons: 'Armas',
  Armor: 'Armaduras',
  Shields: 'Escudos',
  'Ashes of War': 'Cinzas da Guerra',
  Spells: 'Magias',
  Talismans: 'Talismãs',
  'Spirit Ashes': 'Cinzas de espíritos',
  'Flask Upgrades': 'Melhorias de frascos',
  'Upgrade Materials': 'Materiais de aprimoramento',
  'Crafting Materials': 'Materiais de criação',
  Consumables: 'Consumíveis',
  'Key Items': 'Itens-chave',
  Remembrances: 'Lembranças',
  Bosses: 'Chefes',
  NPCs: 'NPCs',
  'NPC Invaders': 'NPCs invasores',
}
export function normalizeMarker(text: string) {
  return text.toLowerCase().normalize('NFD').replace(/\p{M}/gu, '').replace(
    /pedras? de (?:forja|aprimoramento)/g,
    'smithing stone',
  ).replace(/sombrias?/g, 'somber').replace(/[^a-z0-9]+/g, ' ').trim()
}
export function distance(a: Point, b: Point, layer: Layer) {
  return layer === 'overland'
    ? Math.hypot((a.x - b.x) * 10535.41607, (a.y - b.y) * 10543.78491)
    : Math.hypot(a.x - b.x, a.y - b.y) * 8192
}
export function zoomAt(center: Point, ratio: number, offset: Point) {
  return { x: center.x + offset.x * (1 - 1 / ratio), y: center.y + offset.y * (1 - 1 / ratio) }
}
export function filteredMarkers(
  entries: { marker: Marker; key: string }[],
  query: string,
  filters: ReadonlySet<string> | undefined,
  origin: Point | undefined,
  layer: Layer,
) {
  const normalized = normalizeMarker(query)
  const words = normalized.split(' ')
  const ordinary = normalized.includes('smithing stone') && !words.includes('somber') &&
    !words.includes('dragon')
  const result = entries.filter(({ marker, key }) =>
    (!ordinary || /^smithing stones?\b/i.test(marker.title)) &&
    (!filters || filters.has(marker.category)) &&
    words.every((w) =>
      key.split(' ').some((token) => /^\d+$/.test(w) ? token === w : token.startsWith(w))
    )
  ).map(({ marker }) => marker)
  if (origin) result.sort((a, b) => distance(a, origin, layer) - distance(b, origin, layer))
  return result
}

export function mapDestination(value?: string): { layer: Layer; marker?: string } {
  const match = /^(overland|underground|ashen)(?:\/(\d+))?$/.exec(value ?? '')
  return match
    ? { layer: match[1] as Layer, marker: match[2] }
    : { layer: 'overland', marker: value ? 'unsupported' : undefined }
}

export function artworkFor(map: Atlas, pixels: number) {
  return map.levels?.find((l) => l.size >= pixels)?.image ?? map.image
}

export function progressLabel(
  kind: 'region' | 'activated' | 'defeated' | 'collected',
  done: boolean | null | undefined,
  language: 'pt' | 'en',
) {
  const pt = language === 'pt'
  if (done == null) return pt ? 'Progresso desconhecido' : 'Progress unknown'
  const labels = {
    region: pt
      ? ['Região não registrada', 'Região desbloqueada']
      : ['Region not recorded', 'Region unlocked'],
    activated: pt ? ['Graça não ativada', 'Graça ativada'] : ['Not activated', 'Activated'],
    defeated: pt ? ['Chefe não derrotado', 'Chefe derrotado'] : ['Not defeated', 'Defeated'],
    collected: pt ? ['Item não coletado', 'Item coletado'] : ['Not collected', 'Collected'],
  }
  return labels[kind][Number(done)]
}
