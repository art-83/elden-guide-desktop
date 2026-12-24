const headers: Record<string, string> = {
  Name: 'Nome',
  'Set Name': 'Conjunto',
  Type: 'Tipo',
  Phy: 'Fís.',
  Mag: 'Mág.',
  Fire: 'Fogo',
  Fir: 'Fogo',
  Ligh: 'Elét.',
  Ligt: 'Elét.',
  Lit: 'Elét.',
  Holy: 'Sagr.',
  Hol: 'Sagr.',
  Crit: 'Crít.',
  Cri: 'Crít.',
  Boost: 'Reforço',
  Sta: 'Vigor',
  Str: 'FOR',
  Dex: 'DES',
  Int: 'INT',
  Fai: 'FÉ',
  Arc: 'ARC',
  Wgt: 'Peso',
  Skill: 'Habilidade',
  Bst: 'Reforço',
  Rst: 'Resist.',
  Any: 'Passivo',
  Rng: 'Alcance',
  Range: 'Alcance',
  Upgrade: 'Aprimoramento',
  Upgrades: 'Aprimoramentos',
  'Special Effect': 'Efeito especial',
  'How to Acquire': 'Como obter',
  Available: 'Disponível',
  Requires: 'Requisitos',
  'Phy Damage Type': 'Tipo de dano físico',
  'Passive Effects': 'Efeitos passivos',
  'VS Str': 'Impacto',
  'VS Strike': 'Impacto',
  'VS Sla': 'Corte',
  'VS Slash': 'Corte',
  'VS Pie': 'Perfuração',
  'VS Pierce': 'Perfuração',
  Imm: 'Imunidade',
  Immu: 'Imunidade',
  Rob: 'Robustez',
  Robu: 'Robustez',
  Robust: 'Robustez',
  Foc: 'Foco',
  Focus: 'Foco',
  Vit: 'Vitalidade',
  Vita: 'Vitalidade',
  Poi: 'Equilíbrio',
  Poise: 'Equilíbrio',
  'CritBoost': 'Crít. / Reforço',
  'Crit Boost': 'Crít. / Reforço',
  'Guard Boost / Crit': 'Reforço / Crít.',
  'Crit / Guard Boost': 'Crít. / Reforço',
  'Crit Rng Boost': 'Crít. / Alcance / Reforço',
  'Phy (Attack/Guard)': 'Fís. (ataque/guarda)',
  'Sorc Scal': 'Escala de feitiços',
  'Sorc. Scaling': 'Escala de feitiços',
  'Inc Scal': 'Escala de encantamentos',
  'Incant Scaling': 'Escala de encantamentos',
}
export function comparisonLabels(source: string[]) {
  const seen = new Set<string>()
  return source.map((raw) => {
    const key = raw.trim().replace(/\s+/g, ' ').replace(/\.$/, '')
    if (/In-\s*Game.*Section/.test(key)) return 'Seção no jogo'
    const label = Object.hasOwn(headers, key) ? headers[key] : key
    const guard = seen.has(label) && ['Fís.', 'Mág.', 'Fogo', 'Elét.', 'Sagr.'].includes(label)
    seen.add(label)
    return guard ? 'Guarda ' + label.toLowerCase() : label
  })
}

export function localizeComparisons(body: HTMLElement) {
  for (const section of body.querySelectorAll('section:has(> table.equipment-comparison)')) {
    const names = new Map<string, string>()
    for (const link of section.querySelectorAll('details.comparison-text a[href]')) {
      const name = link.textContent?.trim()
      if (name) names.set(link.getAttribute('href')!, name)
    }
    for (
      const table of section.querySelectorAll<HTMLTableElement>(
        ':scope > table.equipment-comparison',
      )
    ) {
      const cells = Array.from(table.rows[0].cells)
      const labels = comparisonLabels(cells.map((cell) => cell.textContent || ''))
      cells.forEach((cell, index) => {
        cell.textContent = labels[index]
        cell.scope = 'col'
      })
      for (const link of table.querySelectorAll('a[href]')) {
        const name = names.get(link.getAttribute('href')!)
        if (name && link.textContent?.trim() && !link.querySelector('img')) link.textContent = name
      }
    }
  }
}
