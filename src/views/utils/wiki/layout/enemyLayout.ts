export function enemyFields(labels: string[]) {
  const boss = labels.includes('Localizações e recompensas')
  const location = labels.indexOf(boss ? 'Localizações e recompensas' : 'Localização')
  if (location < 1 || location > 3) return
  if (!boss) {
    const drops = labels.findIndex((label) => label === 'Gotas' || label === 'Recompensas')
    if (drops > location) return { boss, location, drops }
    return
  }
  const health = labels.indexOf('PV')
  const strong = labels.indexOf('Resistências')
  const weak = labels.indexOf('Fraquezas')
  if (location < health && health < strong && strong < weak) {
    return { boss, location, health, strong, weak }
  }
}

export function formatEnemy(section: HTMLElement) {
  const title = section.firstElementChild
  if (title?.tagName !== 'H1') return
  const parts: Element[] = []
  for (let node = title.nextElementSibling; node; node = node.nextElementSibling) {
    if (
      node.querySelector(':scope > strong:first-child,a[href="#p22226-s1"]') ||
      !node.matches('p,ul,ol')
    ) break
    parts.push(node)
  }
  const fields = enemyFields(parts.map((p) => p.textContent?.trim() ?? ''))
  if (!fields) return
  const { location, boss } = fields
  const prefix = boss ? 'er-boss-' : 'er-enemy-'
  function group(name: string, ...children: Node[]) {
    const div = document.createElement('div')
    div.className = prefix + name
    div.append(...children)
    return div
  }
  function field(start: number, end: number, name: string) {
    const values: Node[] = parts.slice(start + 1, end)
    if (!values.length) values.push(document.createTextNode('—'))
    return group(name, group('section-heading', parts[start]), group('section-content', ...values))
  }
  const aside = document.createElement('aside')
  title.after(aside)
  const image = group('image')
  const name = location === 3 ? parts[0] : document.createTextNode(title.textContent ?? '')
  const type = group('type', ...parts.slice(location === 3 ? 1 : 0, location))
  const panel = group('infobox', group('header', group('name', name), type), image)
  aside.append(panel)
  if (fields.drops !== undefined) {
    if (!parts[fields.drops].childElementCount) parts[fields.drops].textContent = 'Recompensas'
    panel.append(
      field(location, fields.drops, 'location-section'),
      field(fields.drops, parts.length, 'drops-section'),
    )
  } else {
    const { health, strong, weak } = fields
    panel.append(
      field(location, health, 'locations-section'),
      group(
        'hp-row',
        group('hp-label', parts[health]),
        group('hp-value', ...parts.slice(health + 1, strong)),
      ),
      group(
        'affinity-section',
        field(strong, weak, 'strong-panel'),
        field(weak, parts.length, 'weak-panel'),
      ),
    )
  }
  return image
}
