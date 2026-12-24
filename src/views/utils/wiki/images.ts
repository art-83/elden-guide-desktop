export type WikiImage = { src: string; large?: string; alt?: string }
export type ImageIndex = {
  revision: number
  images: Record<string, WikiImage>
  sections: Record<string, string[]>
}

export function localImage(name?: string) {
  return name && /^[a-f0-9]{64}\.(png|jpe?g|gif|webp)$/.test(name)
    ? '/wiki-assets/' + name
    : undefined
}

export function sectionImages(index: ImageIndex, revision: number, section: string) {
  const files = new Map<string, WikiImage>()
  if (index.revision !== revision) return files
  for (const url of index.sections[section] ?? []) {
    const image = index.images[url]
    if (image && localImage(image.src)) files.set(url, image)
  }
  return files
}
