import { type ImageIndex, localImage, sectionImages, type WikiImage } from '../images.ts'
import type { Article } from '../../../types/wiki.ts'
export function populateGallery(
  body: HTMLElement,
  article: Article,
  index: ImageIndex,
  anchors: Map<string, HTMLElement>,
  slot: Element | null | undefined,
  zoom: (image: WikiImage) => void,
) {
  const { sections, revision } = article
  const files = new Map<string, WikiImage>()
  const groups = sections.map(({ section }) => {
    const images = sectionImages(index, revision, section)
    for (const [url, file] of images) files.set(url, file)
    return { section, images }
  })
  const placed = new Set<string>()

  for (const img of body.querySelectorAll<HTMLImageElement>('img[data-image]')) {
    const url = img.dataset.image!
    const file = files.get(url) ?? (localImage(url) ? { src: url } : undefined)
    if (!file) continue
    placed.add(url)
    img.loading = 'lazy'
    img.decoding = 'async'
    img.onerror = () => img.remove()
    img.src = localImage(file.src)!
    if (!img.closest('a[href]')) {
      img.onload = () => {
        if (Math.max(img.naturalWidth, img.naturalHeight) < 48) return
        img.classList.add('zoomable')
        img.tabIndex = 0
        img.setAttribute('role', 'button')
        img.onclick = () => zoom(file)
        img.onkeydown = (e) => {
          if (e.key === 'Enter') zoom(file)
        }
      }
    }
  }
  for (const { section, images } of groups) {
    const gallery = document.createElement('div')
    gallery.className = 'wiki-gallery'
    for (const [url, file] of images) {
      if (placed.has(url)) continue
      const button = document.createElement('button')
      button.type = 'button'
      button.onclick = () => zoom(file)
      const img = document.createElement('img')
      img.alt = file.alt || article.title
      img.loading = 'lazy'
      img.onload = loaded
      img.onerror = () => button.remove()
      img.src = localImage(file.src)!
      button.append(img)
      gallery.append(button)
    }
    if (!gallery.childElementCount) continue
    const anchor = anchors.get(section)
    if (section === sections[0].section && slot) slot.append(gallery)
    else if (anchor?.tagName === 'SECTION') anchor.firstElementChild?.after(gallery)
    else anchor?.after(gallery)
  }
}
function loaded(event: Event) {
  const img = event.target as HTMLImageElement
  if (Math.max(img.naturalWidth, img.naturalHeight) < 48) img.parentElement!.hidden = true
}
