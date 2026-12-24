export function itemHeader(label: string, headings: string[]) {
  if (label.trim() !== 'Nome Tipo de Utilização Requer Localização') return 0
  const end = headings.findIndex((heading) => heading !== 'H4')
  return end < 0 ? headings.length : end
}

export function formatItems(body: HTMLElement) {
  const sections = Array.from(body.querySelectorAll(':scope > section'))
  sections.forEach((section, index) => {
    const label = section.lastElementChild
    if (
      section.firstElementChild?.tagName !== 'H3' || label?.tagName !== 'P' ||
      label.childElementCount
    ) return
    const following = sections.slice(index + 1)
    const size = itemHeader(
      label.textContent ?? '',
      following.map((s) => s.firstElementChild?.tagName ?? ''),
    )
    const items = following.slice(0, size)
    if (!size || items.some((item) => item.childElementCount < 2)) return
    const table = document.createElement('table')
    const headers = table.createTHead().insertRow()
    for (const name of ['Nome', 'Detalhes']) {
      const heading = document.createElement('th')
      heading.scope = 'col'
      heading.textContent = name
      headers.append(heading)
    }
    const rows = table.createTBody()
    for (const item of items) {
      const row = rows.insertRow()
      const title = document.createElement('th')
      title.scope = 'row'
      row.append(title)
      const details = row.insertCell()
      const heading = item.firstElementChild!
      while (heading.nextSibling) details.append(heading.nextSibling)
      title.append(item)
    }
    label.replaceWith(table)
  })
}
