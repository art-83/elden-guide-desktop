import { npcFields, npcIntro } from './npcLayout.ts'
import { missingStatValue, upgradeLabel } from './weaponLayout.ts'
function box(name: string, ...children: Node[]) {
  const node = document.createElement('div')
  node.className = name
  node.append(...children)
  return node
}
function text(node?: Element | null) {
  return node?.textContent?.trim() ?? ''
}

function pairs(items: Element[]) {
  const list = box('stat-list')
  for (let i = 0; i < items.length; i += 2) list.append(box('er-stat-row', items[i], items[i + 1]))
  return list
}

export function formatArmor(section: HTMLElement) {
  const parts = Array.from(section.children).slice(1)
  const damage = parts.findIndex((el) => text(el) === 'Negação de dano')
  let resistance = parts.findIndex((el) => text(el) === 'Resistência')
  if (damage < 0 || resistance < 0) return
  if (
    resistance === damage + 2 && parts[damage + 1].querySelector('br') &&
    parts[resistance + 1]?.querySelector('br')
  ) {
    const panel = box('er-weapon-double-section')
    parts[damage].before(panel)
    for (const n of [damage, resistance]) {
      panel.append(box('armor-group', box('er-weapon-section-heading', parts[n]), parts[n + 1]))
    }
    return
  }
  const weight = parts.findIndex((el, i) => i > resistance && text(el) === 'Peso')
  if (weight < 0) return
  for (const [start, end, count] of [[resistance + 1, weight, 5], [damage + 1, resistance, 8]]) {
    const index = missingStatValue(
      parts.slice(start, end).map((el) => !!el.querySelector(':scope > a')),
      count,
    )
    if (index < 0) continue
    const missing = document.createElement('span')
    missing.textContent = '—'
    missing.title = 'Valor ausente na tradução'
    parts.splice(start + index, 0, missing)
    if (start < resistance) resistance++
  }
  if (
    resistance !== damage + 17 || text(parts[resistance + 11]) !== 'Peso' || !parts[resistance + 12]
  ) return
  const aside = document.createElement('aside')
  parts[0].before(aside)
  const image = box('er-armor-image')
  const location = parts.findIndex((el) => text(el) === 'Localização')
  const beforeMap = location >= 0 && location < damage ? location : damage
  const card = box('er-armor-infobox', box('er-armor-header', ...parts.slice(0, beforeMap)), image)
  if (beforeMap < damage) {
    card.append(
      box('er-armor-map-heading', parts[beforeMap]),
      box('er-armor-map-body', ...parts.slice(beforeMap + 1, damage)),
    )
  }
  aside.append(card)
  card.append(
    box(
      'er-armor-double-section',
      box(
        'armor-group',
        box('er-weapon-section-heading', parts[damage]),
        pairs(parts.slice(damage + 1, resistance)),
      ),
      box(
        'armor-group',
        box('er-weapon-section-heading', parts[resistance]),
        pairs(parts.slice(resistance + 1, resistance + 13)),
      ),
    ),
  )
  const pieces = resistance + 13
  if (
    text(parts[pieces]) === 'Definir as Peças' && parts[pieces + 8] &&
    parts.slice(pieces + 1, pieces + 9).every((el) => el.tagName === 'P')
  ) {
    parts[pieces].textContent = 'Peças do conjunto'
    card.append(
      box('er-weapon-section-heading', parts[pieces]),
      pairs(parts.slice(pieces + 1, pieces + 9)),
    )
  }
  if (location === pieces + 9 && parts[location + 1]) {
    const end = parts.findIndex((p, i) => i > location && text(p) === 'Ver no mapa interativo')
    if (end > location) {
      card.append(
        box('er-armor-map-heading', parts[location]),
        box('er-armor-map-body', ...parts.slice(location + 1, end + 1)),
      )
    }
  }
  return image
}

function groupTabs(panels: HTMLElement[], labels: string[]) {
  if (panels.length < 2) return
  const bar = box('article-tabs')
  panels[0].before(bar)
  const buttons = panels.map((panel, i) => {
    const button = document.createElement('button')
    button.type = 'button'
    button.textContent = labels[i]
    button.onclick = () => {
      select(i)
      panel.dispatchEvent(new CustomEvent('tabchange', { bubbles: true }))
    }
    panel.classList.add('article-panel')
    panel.addEventListener('reveal', () => select(i))
    bar.append(button)
    return button
  })
  function select(index: number) {
    panels.forEach((panel, i) => {
      panel.hidden = i !== index
      buttons[i].setAttribute('aria-pressed', String(index === i))
    })
  }
  select(0)
}

export function formatTabs(body: HTMLElement) {
  for (const tab of body.querySelectorAll('.tabber')) {
    const panels = Array.from(tab.querySelectorAll<HTMLElement>('.tabber__panel')).filter((p) =>
      p.closest('.tabber') === tab
    )
    groupTabs(panels, panels.map((p, i) => p.dataset.tab?.replaceAll('_', ' ') || String(i + 1)))
  }
  let panels: HTMLElement[] = []
  function flush() {
    groupTabs(
      panels,
      panels.map((panel) => upgradeLabel(text(panel.firstElementChild))),
    )
    panels = []
  }
  for (const section of body.querySelectorAll<HTMLElement>(':scope > section')) {
    if (
      section.querySelector('.weapon-upgrades,.source-upgrades') &&
      text(section.firstElementChild).startsWith('Aprimoramentos')
    ) panels.push(section)
    else flush()
  }
  flush()
}

export function reveal(target: HTMLElement) {
  const parents: HTMLElement[] = []
  for (let node: HTMLElement | null = target; node; node = node.parentElement) {
    if (node.classList.contains('article-panel')) parents.unshift(node)
  }
  for (const node of parents) node.dispatchEvent(new Event('reveal'))
}

export function formatNPC(section: HTMLElement) {
  const parts = Array.from(section.children).slice(1, 13)
  const fields = npcFields(parts.map(text))
  if (!fields) return
  const { type, location, role, voice } = fields
  const actor = parts[voice + 1]
  const hasActor = actor?.matches('p') && !actor.childElementCount && text(actor).length < 60
  const intro = parts[voice + (hasActor ? 2 : 1)]
  for (const paragraph of [parts[role + 1], intro]) {
    if (!paragraph?.matches('p')) continue
    for (const node of paragraph.childNodes) {
      if (node.nodeType === Node.TEXT_NODE) node.textContent = npcIntro(node.textContent ?? '')
    }
  }
  const aside = document.createElement('aside')
  parts[0].before(aside)
  const title = type ? parts[0] : document.createTextNode(text(section.firstElementChild))
  const image = box('er-npc-image')
  function cell(start: number, end: number) {
    const values = parts.slice(start + 1, end)
    if (!values.length) values.push(document.createElement('span'))
    if (!text(values[0]) && !values[0].childNodes.length) values[0].textContent = '—'
    return box(
      'er-npc-information-cell',
      box('er-npc-information-label', parts[start]),
      box('er-npc-information-value', ...values),
    )
  }
  const voiced = hasActor ? actor : document.createTextNode('—')
  if (text(actor) === 'O ator de voz vai aqui...') actor.textContent = '—'
  aside.append(
    box(
      'er-npc-infobox',
      box('er-npc-header', box('er-npc-name', title), box('er-npc-type', parts[type])),
      image,
      box('er-npc-section-heading', parts[type + 1]),
      box('er-npc-information-grid', cell(location, role), cell(role, voice)),
      box(
        'er-npc-voiced-row',
        box('er-npc-voiced-label', parts[voice]),
        box('er-npc-voiced-value', voiced),
      ),
    ),
  )
  return image
}
