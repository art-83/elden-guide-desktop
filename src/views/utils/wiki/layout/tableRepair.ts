export function columnRepair(widths: number[][]) {
  const first = widths[0]
  if (!first?.length || widths.length < 2) return
  const size = first.reduce((sum, span) => sum + span, 0)
  const irregular = widths.filter((row) => row.reduce((sum, span) => sum + span, 0) !== size)
  if (!irregular.length) return
  if (
    first.length === size && size > 1 &&
    irregular.every((row) => row.length === 1 && row[0] === size + 1)
  ) {
    return 'heading'
  }
  if (first.join() === '2,2' && irregular.every((row) => row.join() === '1,1')) {
    return 'paired'
  }
  if (
    first.join() === '1,1' && irregular.length === 1 && irregular[0].join() === '1,1,1,1' &&
    widths.length >= 4
  ) return 'comparison'
}

export function repairTable(table: HTMLTableElement) {
  if (table.querySelector('[rowspan]')) return
  const rows = Array.from(table.rows)
  const mode = columnRepair(rows.map((row) => Array.from(row.cells, (cell) => cell.colSpan)))
  if (!mode) return
  for (const row of rows) {
    const cells = Array.from(row.cells)
    if (mode === 'heading' && cells.length === 1) {
      cells[0].colSpan = rows[0].cells.length
    } else if (mode === 'paired' && cells.length === 2) {
      for (const cell of cells) cell.colSpan = 2
    } else if (mode === 'comparison' && cells.length === 4) {
      const label = cells[0].textContent?.trim()
      if (!label || !cells[3].textContent?.trim().startsWith(label)) continue
      for (const extra of cells.slice(1, 3)) {
        cells[0].append(document.createElement('br'), ...extra.childNodes)
        extra.remove()
      }
    }
  }
}
