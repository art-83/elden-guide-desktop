import { localizedHeading, restoreReference } from './wikiTerms.ts'
import { eniaText } from './eniaText.ts'

const topics = [
  'Diálogos de Enia em Elden Ring',
  'Introdução',
  'Sobre as Lembranças',
  'Sobre as Grandes Runas',
  'Sobre a Rainha Marika',
  'Após obter duas Grandes Runas',
  'Ao encontrar os espinhos da Térvore',
  'Quero queimar os espinhos',
  'Como queimar os espinhos',
  'Após queimar a Térvore',
  'Após libertar a Morte Destinada',
]

const daggerSections = [
  'Comparação de alcance das adagas',
  'Guia de adagas',
  'Adagas de Shadow of the Erdtree',
  'Valores base das adagas',
  'Comparação de atributos',
  'Aprimoramento máximo — Padrão',
  'Aprimoramento máximo — Pesado',
  'Aprimoramento máximo — Aguçado',
  'Aprimoramento máximo — Qualidade',
  'Aprimoramento máximo — Fogo',
  'Aprimoramento máximo — Arte da Chama',
  'Aprimoramento máximo — Relâmpago',
  'Aprimoramento máximo — Sagrado',
  'Aprimoramento máximo — Magia',
  'Aprimoramento máximo — Frio',
  'Aprimoramento máximo — Veneno',
  'Aprimoramento máximo — Sangue',
  'Aprimoramento máximo — Oculto',
]

export function sectionTitle(id: string, title: string, pt: boolean) {
  if (pt && id.startsWith('p27893-s')) {
    const label = daggerSections[Number(id.slice('p27893-s'.length)) - 2]
    if (label) return label
  }
  if (pt && (id === 'p25830-s192' || id === 'p25830-s69') && title.includes('23283.md')) {
    return 'Livro de Receitas do Guerreiro Nômade (20)'
  }
  if (!title.trim()) return (pt ? 'Imagem ' : 'Image ') + id.split('-s').at(-1)
  const clean = title
    .replace(/^.*?File:.*?\]\]\s*(?=\[)/u, '')
    .replaceAll('\\[\\[]]', '').replaceAll('[[]]', '')
    .replace(/\[(.*?)\]\(https:\/\/[^\s)]+(?: "[^"]*")?\)/gu, '$1')
    .replace(/^"\)\s*|^\s*§|§\s*$/g, '')
    .replaceAll('\\[', '[').replaceAll('\\]', ']').trim()
  if (id === 'p27301-s16' && !clean) {
    return pt ? 'Lembrança do Gigante de Fogo' : 'Remembrance of the Fire Giant'
  }
  if (pt && id.startsWith('p22499-s')) return topics[Number(id.split('-s')[1]) - 2] ?? clean
  return pt ? localizedHeading(id, clean || title) : clean || title
}

export function dialogueTargets(page: number) {
  if (page === 22499) return Array.from({ length: 10 }, (_, i) => i + 3)
  if (page === 28275 || page === 29208) {
    const start = page === 28275 ? 3 : 4
    return Array.from({ length: 18 }, (_, i) => start + i + Number(i >= 16))
  }
  return []
}

export function formatDialogue(body: HTMLElement, page: number, pt: boolean) {
  for (const heading of body.querySelectorAll('h2,h3,h4,h5,h6')) {
    const id = heading.id || heading.parentElement?.id
    if (!id || heading.childElementCount || !heading.textContent?.trim()) continue
    const value = heading.textContent ?? ''
    const clean = sectionTitle(id, value, pt)
    if (clean !== value) heading.textContent = clean
  }
  const targets = dialogueTargets(page)
  if ([22499, 26457, 21711, 738242, 28384, 23828].includes(page)) {
    const walker = document.createTreeWalker(body, NodeFilter.SHOW_TEXT)
    for (let node = walker.nextNode(); node; node = walker.nextNode()) {
      const value = node.nodeValue ?? ''
      const localized = pt && page === 22499 ? eniaText(value) : value
      const section = pt ? node.parentElement?.closest('section[id]')?.id : 'p' + page + '-s' +
        ({ 22499: 6, 26457: 5, 21711: 1, 738242: 4, 28384: 2, 23828: 7 } as Record<
          number,
          number
        >)[page]
      const corrected = restoreReference(section ?? '', localized, pt)
      if (value !== corrected) node.nodeValue = corrected
    }
  }
  if (!targets.length) return
  const entries = Array.from(body.querySelectorAll('p')).filter((p) =>
    p.textContent?.trim().startsWith('♦') && p.querySelector('a[href^="#p' + page + '-s"]')
  )
  if (
    entries.length !== targets.length ||
    targets.some((n) => !body.querySelector('#p' + page + '-s' + n))
  ) return
  const nav = document.createElement('nav')
  nav.className = 'dialogue-index'
  nav.ariaLabel = pt ? 'Índice de diálogos' : 'Dialogue index'
  entries[0].before(nav)
  entries.forEach((entry, i) => {
    const link = entry.querySelector('a[href^="#p' + page + '-s"]')!
    const id = 'p' + page + '-s' + targets[i]
    link.setAttribute('href', '#' + id)
    if (pt && page === 22499) link.textContent = sectionTitle(id, link.textContent ?? '', true)
    entry.querySelector('br')?.remove()
    nav.append(entry)
  })
  body.classList.add('dialogue-page')
}
