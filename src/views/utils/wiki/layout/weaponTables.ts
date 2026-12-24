import { localizeComparisons } from './equipmentComparison.ts'
import { formatDrops } from './dropLayout.ts'
import { formatItems } from './itemLayout.ts'
import { addSummaryFields, formatSummary, summaryLabels } from './summaryLayout.ts'
import { formatEnemy } from './enemyLayout.ts'
import { repairTable } from './tableRepair.ts'
import { formatArmor, formatNPC, formatTabs } from './articleLayout.ts'
import { flatWeaponGroups, matchesStats, statGroups, upgradeGroups } from './weaponLayout.ts'

function block(className: string, ...children: Node[]) {
  const div = document.createElement('div')
  div.className = className
  div.append(...children)
  return div
}

function restoreFlatStats(section: HTMLElement) {
  const parts = Array.from(section.children).slice(1, 85)
  const groups = flatWeaponGroups(parts.map((el) => el.textContent?.trim() ?? ''))
  if (!groups.length) return
  for (const { index, size } of groups) {
    const table = document.createElement('table')
    const labels = table.insertRow()
    const values = table.insertRow()
    for (let i = 0; i < size; i++) {
      const label = parts[index + 1 + 2 * i]
      const value = parts[index + 2 + 2 * i]
      labels.insertCell().append(...label.childNodes)
      values.insertCell().append(...value.childNodes)
      label.remove()
      value.remove()
    }
    parts[index].after(table)
  }
  const start = parts.findIndex((el) => el.textContent === 'Habilidade')
  const end = parts.findIndex((el, i) =>
    i > start && !!el.querySelector('strong') && el.textContent?.includes('Elden Ring')
  )
  if (end <= start) return
  const properties = parts.slice(start, end)
  const holder = block('flat-properties')
  properties[0].before(holder)
  addSummaryFields(holder, properties, [
    0,
    ...summaryLabels(properties.map((el) => el.textContent?.trim() ?? '')),
  ])
  return holder
}

function formatStats(section: HTMLElement) {
  const tables = Array.from(section.querySelectorAll<HTMLTableElement>(':scope > table'))
  const headings = tables.map((table) => table.previousElementSibling)
  const intro = Array.from(section.children).slice(1)
  const first = intro.indexOf(headings[0]!)
  if (
    first < 1 || !statGroups.every((_, i) => {
      const table = tables[i]
      return table && intro[first + i * 2 + 1] === table &&
        matchesStats(
          i,
          headings[i]?.textContent?.trim(),
          Array.from(table.rows, (row) => row.cells.length),
        )
    })
  ) return
  const parts = intro.slice(0, first)
  const map = parts.findIndex((item) => item.textContent?.trim() === 'Localização')
  const gallery = block('er-weapon-image')
  const header = block('er-weapon-header', ...parts.slice(0, map < 0 ? parts.length : map))
  const panel = block('er-weapon-infobox', header, gallery)
  if (map >= 0) {
    panel.append(
      block('er-weapon-section-heading', parts[map]),
      block('er-weapon-map-body', ...parts.slice(map + 1)),
    )
  }
  const aside = document.createElement('aside')
  aside.append(panel)
  headings[0]!.before(aside)
  const groups = statGroups.map((_, i) => {
    const table = tables[i]
    const attributes = i >= 2
    const group = block('er-weapon-stat-section', block('er-weapon-section-heading', headings[i]!))
    const grid = block(attributes ? 'er-attribute-grid' : 'er-stat-list')
    for (const label of table.rows[0].cells) {
      const name = document.createElement('span')
      const value = document.createElement('strong')
      name.append(...label.childNodes)
      value.append(...table.rows[1].cells[label.cellIndex].childNodes)
      grid.append(block(attributes ? 'er-attribute-cell' : 'er-stat-row', name, value))
    }
    group.append(grid)
    table.remove()
    return group
  })
  panel.append(
    block('er-weapon-double-section', groups[0], groups[1]),
    block('er-weapon-double-section', groups[2], groups[3]),
  )
  const properties = tables[4]
  if (properties?.rows[0]?.cells[0]?.textContent === 'Propriedade') {
    properties.classList.add('weapon-properties')
    panel.append(properties)
  }
  return gallery
}

function formatUpgrades(table: HTMLTableElement) {
  const head = table.tHead
  if (!head || head.rows.length !== 2 || head.rows[0].cells[0]?.textContent !== 'Nível') return
  const labels = Array.from(head.rows[1].cells)
  const groups = upgradeGroups(
    Array.from(head.rows[0].cells).slice(1).map((cell) => ({
      title: cell.textContent ?? '',
      span: cell.colSpan,
    })),
    labels.length + 1,
  )
  const rows = Array.from(table.rows).slice(2)
  if (!groups.length || rows.some((row) => row.cells.length !== labels.length + 1)) return
  const toolbar = block('upgrade-filter')
  toolbar.setAttribute('role', 'group')
  toolbar.setAttribute('aria-label', 'Atributos do aprimoramento')
  table.before(toolbar)
  table.classList.add('weapon-upgrades')
  const options = [...groups, { title: 'Tudo', first: 1, end: labels.length + 1 }]
  const buttons = options.map(({ title }, index) => {
    const button = document.createElement('button')
    button.type = 'button'
    button.textContent = title
    button.onclick = () => select(index)
    toolbar.append(button)
    return button
  })
  function select(index: number) {
    const { first, end } = options[index]
    buttons.forEach((button, i) => button.setAttribute('aria-pressed', String(index === i)))
    groups.forEach((group, i) =>
      head!.rows[0].cells[i + 1].hidden = group.first < first || group.end > end
    )
    labels.forEach((cell, i) => cell.hidden = i + 1 < first || i + 1 >= end)
    for (const row of rows) {
      for (const cell of row.cells) {
        cell.hidden = cell.cellIndex !== 0 && (cell.cellIndex < first || cell.cellIndex >= end)
      }
    }
  }
  select(0)
}

export function formatTables(body: HTMLElement) {
  const section = body.querySelector('section')
  if (!section) return
  localizeComparisons(body)
  formatItems(body)
  formatDrops(body)
  const properties = restoreFlatStats(section)
  const gallery = formatStats(section) ?? formatArmor(section) ?? formatNPC(section) ??
    formatEnemy(section) ?? formatSummary(section)
  if (properties && gallery) gallery.parentElement?.append(properties)
  for (const value of body.querySelectorAll('.er-stat-row > :last-child')) {
    if (/^0(k|xx)$/.test(value.textContent?.trim() ?? '')) {
      value.classList.add('uncertain-stat')
      value.setAttribute(
        'title',
        section.querySelector('h1') ? 'Valor inconsistente na fonte' : 'Inconsistent source value',
      )
    }
  }
  for (const other of body.querySelectorAll<HTMLElement>(':scope > section:not(:first-child)')) {
    formatArmor(other)
  }
  const template = body.querySelector<HTMLTableSectionElement>('table > thead:has(th[rowspan="2"])')
  if (template?.rows[0].cells[0]?.textContent === 'Nível') {
    for (const table of body.querySelectorAll<HTMLTableElement>('table.source-upgrades')) {
      const rows = Array.from(table.rows)
      if (rows.length < 3 || rows.slice(2).some((row) => row.cells.length !== 20)) continue
      rows[0].remove()
      rows[1].remove()
      table.prepend(template.cloneNode(true))
    }
  }
  for (const table of body.querySelectorAll('table')) {
    repairTable(table)
    if (table.parentElement?.closest('table')) continue
    formatUpgrades(table)
    if (Array.from(table.rows).some((row) => row.cells.length >= 8)) {
      table.classList.add('wide-table')
    }
    const scroll = block('table-scroll')
    table.before(scroll)
    scroll.append(table)
  }
  formatTabs(body)
  return gallery
}
