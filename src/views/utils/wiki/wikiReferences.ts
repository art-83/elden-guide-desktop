const references = [
  {
    pattern: /\[\[.*?\]\]\([^)]*\/20769\.md "Mapa interativo"\)/g,
    id: 20769,
    label: 'Mapa interativo de Shadow of the Erdtree',
  },
  {
    pattern: /\[Golden Rune \[9\]\]\(21435\.md "Golden Rune \(9\)\)?/g,
    id: 21435,
    label: 'Runa Dourada (9)',
  },
  {
    pattern: /\[Golden Rune \[10\]\]\(21350\.md "Golden Rune \(10\)\)?/g,
    id: 21350,
    label: 'Runa Dourada (10)',
  },
  {
    pattern: /\[Golden Rune \[13\]\]\(21372\.md "Golden Rune \(13\)\)?/g,
    id: 21372,
    label: 'Runa Dourada (13)',
  },
  {
    pattern: /^\[Livro de Receitas do Guerreiro Nômade .*23283\.md .*\]$/g,
    id: 23283,
    label: 'Livro de Receitas do Guerreiro Nômade (20)',
  },
]

export function inlineReferences(value: string) {
  return references.flatMap(({ pattern, id, label }) =>
    Array.from(
      value.matchAll(pattern),
      (match) => ({ start: match.index!, end: match.index! + match[0].length, id, label }),
    )
  ).sort((a, b) => a.start - b.start)
}

export function restoreInlineLink(node: Node) {
  const value = node.nodeValue ?? ''
  if (!value.includes('.md') || node.parentElement?.closest('a')) return
  const matches = inlineReferences(value)
  if (!matches.length) return
  const fragment = document.createDocumentFragment()
  let cursor = 0
  for (const { start, end, id, label } of matches) {
    const link = document.createElement('a')
    link.href = '#p' + id + '-s1'
    link.textContent = label
    fragment.append(value.slice(cursor, start), link)
    cursor = end
  }
  fragment.append(value.slice(cursor))
  node.parentNode?.replaceChild(fragment, node)
}

export function cleanSourceLinks(body: HTMLElement) {
  for (const id of ['p22858-s26', 'p23872-s8', 'p25035-s76']) {
    const extra = body.querySelector<HTMLElement>(
      '#' + id + ' a[href="#p22341-s1"] + a[href="#p27459-s1"]',
    )
    if (extra?.textContent === 'Pedra de Forja Sombria (1)') extra.hidden = true
  }
  const rune = body.querySelector<HTMLElement>(
    '#p22273-s12 a[href="#p25060-s1"] + a[href="#p21388-s1"]',
  )
  if (rune?.textContent === 'Runa Dourada (3)') rune.hidden = true
  const recipe = body.querySelector('#p24812-s86 li:has(> a[href="#p26072-s1"])')
  if (
    recipe && recipe.querySelectorAll('a').length === 4 &&
    recipe.querySelectorAll('a[href="#p26072-s1"]').length === 4
  ) {
    for (const el of recipe.querySelectorAll<HTMLElement>('a:not(:first-child),br')) {
      el.hidden = true
    }
  }
  for (const quote of body.querySelectorAll('#p22933-s11 em,#p28275-s18 em,#p28284-s10 em')) {
    if (
      quote.nextSibling?.nodeValue?.startsWith('](../../05-characters/npcs/22416.md "Enia")')
    ) {
      const previous = quote.previousSibling
      if (previous?.nodeValue?.endsWith('[')) previous.nodeValue = previous.nodeValue.slice(0, -1)
      quote.nextSibling.nodeValue = quote.nextSibling.nodeValue.replace(
        '](../../05-characters/npcs/22416.md "Enia")',
        '',
      )
      const link = document.createElement('a')
      link.href = '#p22416-s1'
      quote.before(link)
      link.append(quote)
    }
  }
}
