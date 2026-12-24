import type { Category } from '../types/wiki.ts'

const categoryArt: Record<string, string[]> = {
  grace_mimic: ['start', 'getting started', 'primeiros passos', 'inicio'],
  carian_knight_helm: ['character', 'personagem', 'classes'],
  academy_scroll: ['guides', 'guide', 'guias', 'guia', 'walkthrough'],
  map_limgrave_west: ['world', 'mundo', 'locations', 'locais', 'maps', 'mapas'],
  miniature_ranni: ['characters', 'personagens', 'npcs', 'npc'],
  remembrance_of_the_omen_king: ['enemies', 'inimigos', 'bosses', 'chefes'],
  golden_order_greatsword_weapon: [
    'equipment',
    'equipamento',
    'equipamentos',
    'weapons',
    'armas',
    'armor',
    'armaduras',
  ],
  comet_azur_sorcery: [
    'magic and skills',
    'magias e habilidades',
    'magic',
    'magia',
    'magias',
    'spells',
    'skills',
    'habilidades',
  ],
  flask_of_crimson_tears: ['items', 'itens'],
  arsenal_charm_talisman: ['builds', 'build'],
  small_golden_effigy: ['multiplayer', 'multijogador', 'online'],
  godskin_prayerbook: ['lore', 'historia', 'historia e mitologia'],
  telescope: ['reference', 'references', 'referencia', 'referencias'],
}
const artByName = new Map(
  Object.entries(categoryArt).flatMap(([art, names]) => names.map((name) => [name, art] as const)),
)

const sectionName = (text: string) =>
  text.toLowerCase().normalize('NFD').replace(/\p{M}/gu, '').replace(/[^a-z0-9]+/g, ' ')
    .replace(/^ ?\d+ /, '').trim()

/** Matches a section by its title or folder name. Unknown sections have no artwork. */
export function artName(c: Pick<Category, 'path' | 'title'>) {
  return artByName.get(sectionName(c.title)) ??
    artByName.get(sectionName(c.path.split('/').at(-1) ?? ''))
}

export function icon(c: Category) {
  const name = artName(c)
  return name && new URL(`../../../static/icons/categories/${name}.png`, import.meta.url).href
}
