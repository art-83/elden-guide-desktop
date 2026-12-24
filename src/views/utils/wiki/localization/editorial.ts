import { cleanSourceLinks, restoreInlineLink } from '../wikiReferences.ts'
import { portugueseTerms } from './wikiTerms.ts'
import { characterName } from './characterNames.ts'
const eleonora = 'Eleonora, Dedo Sangrento Violeta'

const names = new Map([
  ['Diálogo Enia mais profundo', 'Diálogos de Enia em detalhes'],
  ['Pennisula Chorando', 'Península das Lágrimas'],
  ['Cite alado', 'Foice Alada'],
  ['Eleonora, Violeta Sangrenta Dedo', eleonora],
  ['Eleonora, Violet Bloody Finger', eleonora],
  ["Poleonor's Poleblade", 'Lâmina Dupla de Eleonora'],
  ["Eleonora's Poleblade", 'Lâmina Dupla de Eleonora'],
  ['Finger Remedy Furlcalling', 'Remédio de Dedo Invocador'],
  ['Purificando a Lágrima de Cristal', 'Lágrima de Cristal Purificadora'],
  ['Caçador de Dedos Sangrenta Yura', 'Yura, Caçador de Dedos Sangrentos'],
  ['O Roar de Greyoll', 'Rugido de Greyoll'],
  ['A chama de Aghel', 'Chama de Agheel'],
  ['Chama de Aghel', 'Chama de Agheel'],
  ['Caçador de Dedos Sangrento Yura', 'Yura, Caçador de Dedos Sangrentos'],
  ['A questline de Yura', 'A missão de Yura'],
  ['Finger Flamengo Remedy', 'Remédio de Dedo Invocador'],
  ['Dedo Furcaling', 'Remédio de Dedo Invocador'],
  ['2a Igreja de Marika', 'Segunda Igreja de Marika'],
])

const namePattern = new RegExp(Array.from(names.keys()).join('|'), 'gu')

export function editorialTitle(title: string) {
  if (title === 'Busca e detalhes relacionados com Eleonora, Violet Bloody Finger em Elden Ring') {
    return 'Missão de Eleonora e detalhes da invasão'
  }
  return title.replace(namePattern, (match) => names.get(match) ?? match)
}

const swordLore =
  'Eleonora dominava a espada a tal ponto que comparavam seus ataques a um turbilhão. Agora, porém, o sangue amaldiçoado mancha seu legado.'
const passages = new Map([
  [
    'O kasa de ferro do homem que se chama Shabriri. Feito para imitar os chapéus de palha tecidos usados na Terra dos Juncos.',
    'Kasa de ferro do homem que se apresenta como Shabriri. Seu formato imita os chapéus de palha trançada usados na Terra dos Juncos.',
  ],
  [
    'O homem, conhecido como Yura, manteve uma mulher nos confins mais profundos do seu coração.',
    'O homem, antes conhecido como Yura, guardava uma mulher no fundo do coração.',
  ],
  [
    'A Terra dos Juncos há muito tempo está presa numa guerra civil miserável, durante a qual permaneceu alienada das culturas dos seus vizinhos. Não é de admirar que toda a nação tenha sucumbido à loucura encharcada de sangue, ou assim se diz.',
    'Uma longa e cruel guerra civil isolou a Terra dos Juncos das culturas vizinhas. Dizem que, por isso, não surpreende que a nação inteira tenha sucumbido a uma loucura sangrenta.',
  ],
  ['Invasão de NPC', 'NPC invasora'],
  [' é um ', ' é uma '],
  ['. Ela pode ser encontrada no ', '. Você pode encontrá-la na '],
  ['. Ela estava previamente familiarizado com ', '. Ela já conhecia '],
  ['Gotas', 'Recompensas'],
  [
    'A domínio da espada por Eleonora era tal que seu ataque foi comparado a um turbilhão, mas agora seu legado está manchado pelo sangue amaldiçoado.',
    swordLore,
  ],
  [
    'Sua maestria da espada era tal que seu ataque foi comparado a um turbilhão, mas agora seu legado está manchado por sangue amaldiçoado.',
    swordLore,
  ],
  [' pode ser encontrada no ', ' pode ser encontrada na '],
  ['Se derrotado, cai:', 'Ao derrotar Eleonora, você recebe os seguintes itens.'],
  ['Esta é uma parte da questline ', 'A invasão faz parte da missão de '],
  [
    'Se o jogador tem seguido a questline de Yura, ele estará deitado no centro de ',
    'Se você acompanhou a missão de Yura, ele estará deitado no centro da ',
  ],
  [
    'Se a questline de Yura é completamente ignorada, avançar para o ',
    'Se você ignorou a missão de Yura, chegar ao ',
  ],
  [
    ' deve desencadear sua invasão na Igreja.',
    ' deve desencadear a invasão de Eleonora na igreja.',
  ],
  ['Se ela ainda não invadir, tente recuperar o ', 'Se ela ainda não invadir, tente recuperar a '],
  [
    ' do último local conhecido de Yura, então volte para a Igreja.',
    ' no último local conhecido de Yura e volte à igreja.',
  ],
  ['Pode curar 1 vez', 'Pode se curar 1 vez.'],
  ['Ela é a sua mulher ', 'Ela empunha a '],
  ['poleslamida', 'Lâmina Dupla de Eleonora'],
  [', que lida com ', ', que causa dano do tipo '],
  ['. Pode usar sua habilidade.', '. Ela também pode usar a habilidade da arma.'],
  ['Usa encantamentos de comunhão de dragões - ', 'Usa os encantamentos da Comunhão do Dragão '],
  [', Bloody Fingers são "', ', os Dedos Sangrentos são “'],
  ['Maculado', 'Maculados'],
  [' retido em thrall pelo sangue de fossa', ' subjugados pelo sangue impuro'],
  [
    ', implicando que este personagem é um manchado.',
    '”. Isso sugere que Eleonora é uma Maculada.',
  ],
  [
    'Leme de ferro preto usado por cavaleiros Drake.',
    'Elmo de ferro negro usado pelos Cavaleiros Dragão. ',
  ],
  [
    'Apresenta os despojos de uma captura de dragão como um emblema de orgulho como caçador de dragões e participante da comunhão.',
    'Os despojos de um dragão simbolizam o orgulho de quem caça dragões e participa da comunhão.',
  ],
  [
    'Desde o nascimento, os cavaleiros de Drake não falam uma palavra. Passam a vida perseguindo a força dos dragões, pela sua sublime beleza e inspiração de temor.',
    'Desde o nascimento, os Cavaleiros Dragão não pronunciam uma palavra. Passam a vida em busca da força dos dragões, atraídos por sua beleza sublime e pelo temor que inspiram.',
  ],
  [
    'Naginata twinned forjada na Terra dos Reeds. A arma escolhida da Eleonora, Violet Bloody Finger.',
    'Naginata dupla forjada na Terra dos Juncos. É a arma preferida de ' + eleonora + '.',
  ],
  [
    'Selo de sangue de Drake sem forma com uma crista de comunhão de dragão.',
    'Selo informe de sangue de dragão com o emblema da Comunhão do Dragão. ',
  ],
  [
    'O sacrifício devorador do coração dá poder.',
    'Devorar o coração em sacrifício concede poder. ',
  ],
  [
    "Na verdade, a comunhão do dragão é muito primitiva na natureza para o termo '",
    'A natureza da Comunhão do Dragão é tão primitiva que o termo ',
  ],
  ['"Incantação" a ser apropriada.', '“encantamento” mal a descreve. '],
  [
    'Este selo escala encantamentos com um atributo arcano.',
    'Este selo aumenta o poder dos encantamentos de acordo com o atributo Arcano.',
  ],
  [
    'Leme feito de tiras de ferro presas juntas, usado por guerreiros da terra de Reeds.',
    'Elmo feito de tiras de ferro unidas, usado pelos guerreiros da Terra dos Juncos.',
  ],
  [
    'Uma lágrima de cristal formou-se lentamente sobre a idade em que a recompensa do Erdtree cai no chão.',
    'Uma lágrima de cristal que se formou lentamente ao longo das eras, onde as bênçãos da Térvore caem sobre o solo.',
  ],
  [
    'Pode ser misturado no Flask of Wonderous Physick. A mistura resultante purifica a maldição de Mohg, o terrível rito de sangue do Senhor do Sangue.',
    'Pode ser misturada no Elixir Magnífico. A mistura purifica a maldição do terrível rito de sangue de Mohg, Senhor do Sangue.',
  ],
])

export function editorialText(value: string, isEleonora: boolean) {
  if (isEleonora && passages.has(value)) return passages.get(value)!
  return editorialTitle(value)
}

const relatedPassages = new Map([
  [
    'p22302-s2',
    new Map([
      ['Obtido pela derrota ', 'Você obtém a arma ao derrotar '],
      [', no ', ', na '],
      ['Não tem que completar ', 'Não é preciso concluir a missão de '],
      [' linha de busca para obter esta arma', ' para obter esta arma.'],
    ]),
  ],
  [
    'p27014-s2',
    new Map([
      ['Obtido ao derrotar ', 'Você recebe a lágrima ao derrotar '],
      [' em ', ', no '],
      ['<br>', 'Mapa'],
      ['Ela invadirá como parte da conclusão de ', 'Eleonora invade no fim da missão de '],
      [' questline ou se alguém avançou para o ', ' ou quando você chega ao '],
    ]),
  ],
  [
    'p28339-s3',
    new Map([
      ['Falar com ele vai recompensar o ', '. Fale com ele para receber a '],
      [' e conduzir a uma batalha com ', ' e iniciar o combate contra '],
      [' irá recompensar-vos com o ', ' concede a '],
    ]),
  ],
])

export function relatedText(value: string, section: string) {
  return relatedPassages.get(section)?.get(value) ?? value
}

export function editArticle(body: HTMLElement) {
  const page = Number(body.querySelector('section')?.id.match(/^p(\d+)-/)?.[1])
  const isEleonora = page === 22309
  const relatedPages = body.querySelector('#p22302-s2,#p27014-s2,#p28339-s3')
  const links: Node[] = []
  const walker = body.ownerDocument.createTreeWalker(body, NodeFilter.SHOW_TEXT)
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    const original = node.nodeValue
    if (!original || !original.trim()) continue
    const href = node.parentElement?.closest('a[href]')?.getAttribute('href')
    const target = href ? Number(href.match(/^#p(\d+)-/)?.[1]) : page
    const localized = editorialText(characterName(target, original), isEleonora)
    const result = relatedPages
      ? relatedText(localized, node.parentElement?.closest('section[id]')?.id ?? '')
      : localized
    const section = node.parentElement?.closest('section[id],h2[id],h3[id],h4[id]')?.id ?? ''
    const edited = portugueseTerms(section, result)
    if (edited !== original) node.nodeValue = edited
    if (edited.includes('.md')) links.push(node)
  }
  for (const node of links) restoreInlineLink(node)
  cleanSourceLinks(body)
}
