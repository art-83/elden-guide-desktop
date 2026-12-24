import type { Atlas } from '../../../src/views/types/atlas.ts'
import {
  artworkFor,
  distance,
  filteredMarkers,
  mapDestination,
  normalizeMarker,
  progressLabel,
  zoomAt,
} from '../../../src/views/utils/atlas.ts'

Deno.test('stone searches distinguish upgrade tiers and variants in both languages', () => {
  const entries = [
    'Smithing Stone [1]',
    'Somber Smithing Stone [1]',
    'Smithing Stone [10]',
    'Smithing Stone (1) - 3x',
  ].map((title, i) => ({
    marker: {
      title,
      id: String(i),
      category: 'Upgrade Materials',
      icon: '',
      description: '',
      x: i / 4,
      y: 0,
    },
    key: normalizeMarker(title),
  }))
  const ids = (q: string, c = '') =>
    filteredMarkers(
      entries,
      q,
      c ? new Set([c]) : undefined,
      { x: 1, y: 0 },
      'overland',
    ).map((m) => m.id)
      .join()
  if (
    ids('Pedra de aprimoramento 1') !== '3,0' ||
    ids('Smithing Stone [1]') !== '3,0' ||
    ids('Pedra de Forja Sombria 1') !== '1' || ids('stone', 'Armor') !== ''
  ) throw Error('Incorrect result set or order')
})
Deno.test('zoom preserves cursor position and distance uses layer units', () => {
  const center = { x: 0.25, y: 0.5 }, offset = { x: 0.25, y: -0.25 }
  const point = zoomAt(center, 2, offset)
  if (point.x + offset.x / 2 !== 0.5 || point.y + offset.y / 2 !== 0.25) {
    throw Error('Anchor moved')
  }
  const end = { x: .75, y: .5 }
  if (
    distance(center, end, 'ashen') !== 4096 ||
    distance(center, end, 'underground') !== 4096 ||
    Math.round(distance(center, end, 'overland')) !== 5268
  ) throw Error('Wrong units')
})

Deno.test('map references preserve the layer and never resolve unsupported markers as base game points', () => {
  for (const layer of ['overland', 'underground', 'ashen']) {
    const dest = mapDestination(layer + '/3888')
    if (dest.layer !== layer || dest.marker !== '3888') {
      throw Error('Incorrect map target')
    }
  }
  if (
    mapDestination('unsupported').marker !== 'unsupported' ||
    mapDestination('overland/1/2').marker !== 'unsupported' ||
    mapDestination().marker
  ) throw Error('Incorrect fallback')
})

Deno.test('the map uses the smallest available image covering the viewport', () => {
  const map: Atlas = {
    layer: 'overland',
    markers: [],
    image: 'full',
    levels: [{ size: 1024, image: 'small' }, { size: 2048, image: 'medium' }],
  }
  if (
    artworkFor(map, 1024) !== 'small' || artworkFor(map, 1025) !== 'medium' ||
    artworkFor(map, 4096) !== 'full' ||
    artworkFor({ ...map, levels: undefined }, 100) !== 'full'
  ) throw Error('Incorrect artwork')
})

Deno.test('map progress keeps unknown separate from inactive events', () => {
  if (
    progressLabel('activated', undefined, 'pt') !== 'Progresso desconhecido' ||
    progressLabel('defeated', true, 'en') !== 'Defeated' ||
    progressLabel('collected', false, 'pt') !== 'Item não coletado' ||
    progressLabel('activated', true, 'pt') !== 'Graça ativada'
  ) throw Error('Invalid event status')
})
