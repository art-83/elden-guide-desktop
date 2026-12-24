import type { Article, Catalog, Edition, InstallProgress, Language } from '../types/wiki.ts'
import type { Atlas, Layer } from '../types/atlas.ts'
import type { ImageIndex } from '../utils/wiki/images.ts'

import { execute } from './bridge.ts'
function request<T>(method: string, input: object) {
  return execute<T>('wiki.' + method, [input])
}
export function fetchCatalog(language: Language) {
  return request<Catalog>('catalog', { language })
}
export type WikiSource = 'file' | 'folder'
export const installWiki = (source: WikiSource) =>
  execute<{ build: string }>('wiki.install', [source])
export const fetchEditions = () => execute<Edition[]>('wiki.editions', [])
export const fetchInstallProgress = () => execute<InstallProgress>('wiki.progress', [])
export const removeEdition = (id: string) => execute<void>('wiki.remove', [id])
export const activateEdition = (id: string) => execute<void>('wiki.activate', [id])
export function fetchArticle(language: Language, build: string, pageId: number, section: string) {
  return request<Article>('article', { language, build, pageId, section })
}
export function fetchAtlas(layer: Layer) {
  return request<Atlas>('map', { layer })
}
export function fetchMapProgress(layer: Layer) {
  return request<Pick<Atlas, 'characters' | 'positions'>>('map', { layer, progressOnly: true })
}
export async function fetchImageIndex(
  pageId: number,
  signal?: AbortSignal,
): Promise<ImageIndex | undefined> {
  const response = await fetch('/wiki-assets/' + pageId + '.json', { signal })
  return response.ok ? response.json() : undefined
}
