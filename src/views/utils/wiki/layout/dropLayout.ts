const dropLabels = new Set([
  'Quantidade',
  'Amigável',
  'Afetado pela descoberta',
  'Informações da descoberta',
  'Informações adicionais',
  'Localização',
  'Observações',
])

export function dropFields(value: string, headers: string[]) {
  const rate = value.match(/^\s*(\d+(?:[.,]\d+)?%?(?:\s*[-~–]\s*\d+(?:[.,]\d+)?)?%)\s*/)
  if (!rate) return []
  const fields = [rate[1]]
  let tail = value.slice(rate[0].length)
  if (headers.length > 3 && headers[2] === 'Quantidade') {
    const quantity = tail.match(/^((?:x\d+(?:(?:,?\s+(?:ou )?)x\d+)*)|-|\?\?|N\/A)(?:\s+|$)/i)
    if (quantity) {
      fields.push(quantity[1])
      tail = tail.slice(quantity[0].length)
      if (headers.length === 5 && headers[3] !== 'Amigável') {
        const discovery = tail.match(/^(Sim|Não|-|\?\?|N\/A)(?:\s+|$)/i)
        if (discovery) {
          fields.push(discovery[1])
          tail = tail.slice(discovery[0].length)
        }
      }
    }
  }
  return [...fields, tail]
}

function appendDrop(row: HTMLTableRowElement, paragraph: Element, headers: string[]) {
  const nodes = Array.from(paragraph.childNodes)
  const index = nodes.findIndex((n) =>
    n.nodeType === Node.TEXT_NODE && /^\s*\d[^%]*%/.test(n.textContent ?? '')
  )
  const fields = index > 0 ? dropFields(nodes[index].textContent ?? '', headers) : []
  if (!fields.length) {
    const cell = row.insertCell()
    cell.colSpan = headers.length
    cell.append(paragraph)
    return
  }
  row.insertCell().append(...nodes.slice(0, index))
  for (const field of fields.slice(0, -1)) row.insertCell().textContent = field
  const notes = row.insertCell()
  notes.colSpan = headers.length - fields.length
  notes.append(fields.at(-1)!, ...nodes.slice(index + 1))
  paragraph.remove()
}

export function formatDrops(body: HTMLElement) {
  const sections = Array.from(body.querySelectorAll(':scope > section'))
  const titles = sections.map((section) =>
    section.querySelector(':scope > h4:first-child')?.textContent?.trim() ?? ''
  )
  for (let i = 0; i < sections.length - 2; i++) {
    if (!['Item', 'Nome do item'].includes(titles[i]) || titles[i + 1] !== 'Chance de obtenção') {
      continue
    }
    let end = i + 2
    while (
      end < sections.length && dropLabels.has(titles[end]) &&
      sections[end - 1].childElementCount === 1
    ) end++
    if (end < i + 3 || sections[i].childElementCount !== 1) continue
    const group = sections.slice(i, end)
    const paragraphs = Array.from(group.at(-1)!.children).slice(1)
    if (!paragraphs.some((p) => p.matches('p') && p.textContent?.includes('%'))) continue
    const table = document.createElement('table')
    const head = table.createTHead().insertRow()
    const rows = table.createTBody()
    sections[i].before(table)
    for (const section of group) {
      const cell = document.createElement('th')
      const title = section.firstElementChild!
      title.id = section.id
      cell.append(title)
      head.append(cell)
      section.remove()
    }
    const headers = titles.slice(i, end)
    for (const paragraph of paragraphs) {
      if (paragraph.matches('p')) appendDrop(rows.insertRow(), paragraph, headers)
      else {
        const cell = rows.insertRow().insertCell()
        cell.colSpan = headers.length
        cell.append(paragraph)
      }
    }
  }
}
