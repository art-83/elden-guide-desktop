const fields = new Set([
  'Localização',
  'Efeito',
  'Efeitos',
  'Tipo de habilidade',
  'Custo de PF',
  'Encarregado',
  'Localizado em',
  'DLC',
  'Inimigos',
  'NPCs',
  'Chefes',
  'Habitantes',
  'Tipo de Ortográfico',
  'Fendas usadas',
  'Requisitos',
  'Inteligência',
  'Fé',
  'Arcano',
  'Peso',
  'Artesanato',
  'Obtido',
  'Valor de Venda',
  'Detalhes',
  'Escalonamento',
  'Com',
  'Níveis recomendados',
  'Custo HP',
  'Custo de Invocação',
  'Material de Atualização',
  'Tipo de item',
  'Tipo',
  'Ativar atributos',
  'Destreza',
  'Fortitude',
  'Força',
  'Mente',
  'Vitalidade',
  'Nível de Runa',
  'Locais Conhecidos',
  'Tipo de Munições',
  'Poder de ataque',
  'Crít.',
  'Mág.',
  'Fís.',
  'Elét.',
  'Tipo de dano',
  'Sagrado',
  'Fogo',
  'Setas / Parafusos',
  'Cinzas Espirituais',
  'Habilidades e feitiços',
  'Foco',
  'Lágrima alternativa',
  'Atributos',
  'Arma alternativa',
  'Equipamento',
  'Espalhamento de Flosk',
  'Estatísticas Secundárias',
  'Classe',
  'Estatísticas Primárias',
  'Selo / Pessoal',
  'Requerido Para',
  'Categoria',
  'Tratamento',
  'Mitigado por',
  'Curado por',
  'Stat Resistive',
  'Habilidade',
  'Aprimoramento',
  'Afinidade',
  'Efeitos passivos',
])
const labels = new Map([
  ['Tipo de Ortográfico', 'Tipo de magia'],
  ['Fendas usadas', 'Espaços usados'],
  ['Encarregado', 'Carregável'],
  ['Custo HP', 'Custo de PV'],
  ['Espalhamento de Flosk', 'Distribuição dos frascos'],
  ['Selo / Pessoal', 'Selo / Cajado'],
  ['Setas / Parafusos', 'Flechas / Virotes'],
  ['Material de Atualização', 'Material de aprimoramento'],
  ['Stat Resistive', 'Resistência'],
])

export function summaryLabels(lines: string[]) {
  if (lines.length < 2 || lines.length > 90) return []
  return lines.flatMap((value, i) => (i || value === 'Categoria') && fields.has(value) ? [i] : [])
}

export function addSummaryFields(parent: HTMLElement, parts: Element[], indices: number[]) {
  const list = document.createElement('dl')
  list.className = 'summary-fields'
  for (const [i, start] of indices.entries()) {
    const field = document.createElement('dt')
    const value = document.createElement('dd')
    const label = parts[start]
    const corrected = labels.get(label.textContent?.trim() ?? '')
    if (corrected && !label.childElementCount) label.textContent = corrected
    field.append(label)
    value.append(...parts.slice(start + 1, indices[i + 1]))
    if (!value.childNodes.length) field.className = 'summary-group'
    list.append(field, value)
  }
  parent.append(list)
}

export function formatSummary(section: HTMLElement) {
  if (!section.firstElementChild?.matches('h1') || section.querySelector('aside')) return
  const parts = Array.from(section.children).slice(1, 93)
  const end = parts.findIndex((el) =>
    el.matches('p') && (el.querySelector('a[href="#p22226-s1"]') ||
      (el.querySelector('strong') && el.textContent?.includes('Elden Ring')))
  )
  if (end < 2) return
  const intro = parts.slice(0, end)
  if (intro.some((el) => !el.matches('p,ul,ol'))) return
  const indices = summaryLabels(intro.map((el) => el.textContent?.trim() ?? ''))
  const region = intro.slice(0, 2).some((el) => el.textContent?.trim() === 'Região')
  if ((!indices.length && !region) || indices[0] > 6) return
  const aside = document.createElement('aside')
  const panel = document.createElement('div')
  panel.className = 'er-summary-infobox'
  const header = document.createElement('div')
  header.className = 'er-summary-header'
  const gallery = document.createElement('div')
  gallery.className = 'er-summary-image'
  intro[0].before(aside)
  if (indices[0] !== 0) header.append(intro[0])
  aside.append(panel)
  panel.append(header, gallery, ...intro.slice(1, indices[0]))
  if (indices.length) addSummaryFields(panel, intro, indices)
  return gallery
}
