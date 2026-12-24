import { tarnished } from './tarnished.ts'
import { worldNumbers } from './worldNumbers.ts'

const lootHeadings = new Map([
  ['p20555-s3', 'Itens deixados pelos cães'],
  ['p20717-s4', 'Itens deixados pelos Brotos de Miranda'],
  ['p20757-s32', 'Ataques de Rennala, Rainha da Lua Cheia, e como reagir'],
  ['p20796-s3', 'Recompensas do Guerreiro Bastardo'],
  ['p21260-s3', 'Itens deixados pelos Albinaúricos de Segunda Geração'],
  ['p21331-s10', 'Itens obtidos'],
  ['p21679-s3', 'Recompensas de Anastasia, Devoradora de Maculados'],
  ['p22083-s4', 'Itens deixados pelos cães errantes'],
  ['p22203-s3', 'Recompensas do Mercenário de Kaiden'],
  ['p22296-s3', 'Localizações e recompensas dos Escaravelhos de Lágrimas'],
  ['p23260-s3', 'Itens deixados pelas Ascídias Terrestres'],
  ['p23574-s3', 'Soldado do Falcão Caído — itens e chances de obtenção'],
  ['p23778-s3', 'Recompensas da Dama Alada Cantora'],
  ['p24485-s4', 'Soldado do Falcão Caído — itens e chances de obtenção'],
  ['p25366-s4', 'Itens deixados pelas ovelhas'],
  ['p25904-s7', 'Itens deixados pelos caranguejos'],
  ['p25959-s4', 'Itens deixados pelos soldados de infantaria'],
  ['p26125-s5', 'Recompensas da Mão Enlouquecedora'],
  ['p26231-s3', 'Itens deixados pelo Bandido Esquelético'],
  ['p26265-s3', 'Itens deixados pelo Limo Esquelético'],
  ['p26748-s15', 'Ataques de Maliketh, a Lâmina Negra, e como reagir'],
  ['p26816-s4', 'Itens deixados pelos nobres'],
  ['p26907-s4', 'Onde obter o Vaga-lume Negro'],
  ['p27587-s3', 'Itens deixados pelos cavalos'],
  ['p27598-s4', 'Recompensas do Mineiro de Pedrilhante'],
  ['p28182-s7', 'Soldado do Falcão Caído — itens e chances de obtenção'],
  ['p28228-s8', 'Itens deixados pelo Broto de Miranda Gigante'],
  ['p28252-s4', 'Itens deixados pelos ratos gigantes'],
  ['p28347-s3', 'Recompensas de Nerijus, Dedo Sangrento'],
  ['p28355-s3', 'Recompensas de Okina, Dedo Sangrento'],
  ['p28502-s3', 'Itens deixados pelos semihumanos'],
  ['p28861-s3', 'Javali — itens e chances de obtenção'],
  ['p28984-s3', 'Itens deixados pelas Águas-Vivas Espirituais'],
  ['p738242-s5', 'Recompensas do Nobre da Máscara Quebrada'],
])

const missingReferences = new Map([
  ['p26457-s5', ['Spirit Jellyfish Ashes', 'Cinzas de Água-Viva Espiritual']],
  ['p21711-s1', ['Furlcalling Finger Remedy', 'Remédio de Dedo Invocador']],
  ['p738242-s4', ['Law of Regression', 'Lei da Regressão']],
  ['p28384-s2', ['', '']],
  ['p23828-s7', ['', '']],
])

export function localizedHeading(section: string, title: string) {
  if (/gotas/i.test(title)) return lootHeadings.get(section) ?? portugueseTerms(section, title)
  return portugueseTerms(section, title)
}

export function restoreReference(section: string, value: string, pt: boolean) {
  if (!value.includes('[[]]')) return value
  if (section === 'p22499-s6') {
    return pt
      ? value.replace('Os [[]]', 'Os Dois Dedos tratam')
      : value.replace('The [[]] treats', 'The Two Fingers treat')
  }
  if (pt && section === 'p26457-s5') {
    return value.replace(
      'Invoque seu [[]] que você adquiriu no início do jogo para desbloquear o selo.',
      'Use as Cinzas de Água-Viva Espiritual para romper o selo.',
    )
  }
  const reference = missingReferences.get(section)
  return reference ? value.replace('[[]]', reference[Number(pt)]) : value
}

export function lootTerms(value: string) {
  if (!value.includes('Gotas')) return value
  return value
    .replaceAll(
      'Notas de Gotas de Itens do Tipo Inimigo',
      'Notas sobre itens deixados pelos inimigos',
    )
    .replaceAll('Gotas Inimigo', 'Itens deixados pelos inimigos')
    .replaceAll('Gotas Virgens do Raptor', 'Recompensas das Virgens Abdutoras')
    .replaceAll(
      'Gotas Albinaúricas de Segunda Geração',
      'Itens deixados pelos Albinaúricos de Segunda Geração',
    )
    .replaceAll('Nobres Gotas Quebradas da Máscara', 'Recompensas do Nobre da Máscara Quebrada')
    .replaceAll('Gotas Nobres de Pele de Deus', 'Recompensas do Nobre da Pele Divina')
    .replaceAll('Gotas e Taxas de Queda', 'Recompensas e chances de obtenção')
    .replaceAll('Gotas caem das paredes pf', 'Lesmas caem das paredes')
    .replaceAll('Gotas bastante rapidamente', 'É possível obter o item rapidamente')
    .replaceAll('Gotas para derrotar', 'Recompensa por derrotar')
    .replaceAll('Gotas como uma recompensa', 'Recompensa')
    .replaceAll('Gotas Furlchaming Dedo Remédio', 'Recompensa: Remédio de Dedo Invocador')
    .replaceAll('Gotas Veja Abaixo', 'Recompensas abaixo')
    .replaceAll('Gotas Garantidas', 'Recompensas garantidas')
    .replace(/\bGotas (?=de |do |da |das |dos |daqueles |apenas |em |ao |após )/gu, 'Recompensa ')
    .replace(/\bGotas (?=um |x?\d|~|Escaravelho)/gu, 'Deixa ')
    .replace(/\bGotas\b/gu, 'Recompensas')
}

export function portugueseTerms(section: string, value: string) {
  const text = worldNumbers(section, tarnished(section, value))
  return lootTerms(text).replace(/\bElden anel\b/gi, 'Elden Ring').replaceAll(
    'Tipo de Ortográfico',
    'Tipo de magia',
  ).replaceAll(
    'Fendas usadas',
    'Espaços usados',
  )
}
