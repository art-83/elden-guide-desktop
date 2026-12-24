export type Point = { x: number; y: number }
export type Marker = Point & {
  eventKind?: 'region' | 'activated' | 'collected' | 'defeated'
  id: string
  title: string
  titlePT?: string
  descriptionPT?: string
  category: string
  icon: string
  photo?: string
  description: string
  pageId?: number
}
export type Layer = 'overland' | 'underground' | 'ashen'
export type Atlas = {
  levels?: { size: number; image: string }[]
  layer: Layer
  image: string
  markers: Marker[]
  characters?: {
    status?: Record<string, boolean>
    slot: number
    name: string
    level: number
    place: { pt: string; en: string }
  }[]
  positions?: (Point & { slot: number; name: string })[]
}
