import { type ImageIndex, localImage } from './wiki/images.ts'

export function artKey(name: string) {
  return name.normalize('NFKD').toLowerCase().replace(/[^a-z0-9]/g, '')
}

/** Wiki pages cover every upgrade level of an item. */
export function baseName(name: string) {
  return name.replace(/\s*\+\d+$/, '')
}

export function equipmentArt(name: string, index?: ImageIndex) {
  const key = artKey(name)
  if (!index || !key) return
  for (const [url, image] of Object.entries(index.images)) {
    const filename = url.split('/').pop() ?? ''
    if (artKey(image.alt ?? '') === key || artKey(filename).startsWith(key)) {
      const path = localImage(image.src)
      if (path) return path
    }
  }
}
