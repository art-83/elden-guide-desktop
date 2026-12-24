import { artName } from '../../../src/views/utils/categoryArt.ts'

const edition = [
  ['01-start', '01 · Start', '01 · Primeiros passos', 'grace_mimic'],
  ['02-character', '02 · Character', '02 · Personagem', 'carian_knight_helm'],
  ['03-guides', '03 · Guides', '03 · Guias', 'academy_scroll'],
  ['04-world', '04 · World', '04 · Mundo', 'map_limgrave_west'],
  ['05-characters', '05 · Characters', '05 · Personagens', 'miniature_ranni'],
  ['06-enemies', '06 · Enemies', '06 · Inimigos', 'remembrance_of_the_omen_king'],
  ['07-equipment', '07 · Equipment', '07 · Equipamento', 'golden_order_greatsword_weapon'],
  ['08-magic-and-skills', '08 · Magic and skills', '08 · Magias e habilidades', 'comet_azur_sorcery'],
  ['09-items', '09 · Items', '09 · Itens', 'flask_of_crimson_tears'],
  ['10-builds', '10 · Builds', '10 · Builds', 'arsenal_charm_talisman'],
  ['11-multiplayer', '11 · Multiplayer', '11 · Multijogador', 'small_golden_effigy'],
  ['12-lore', '12 · Lore', '12 · História e mitologia', 'godskin_prayerbook'],
  ['13-reference', '13 · Reference', '13 · Referências', 'telescope'],
]

function equal(actual: unknown, expected: unknown) {
  if (actual !== expected) throw new Error(`${actual} !== ${expected}`)
}

Deno.test('sections find their artwork by title or folder name in any order', () => {
  for (const [path, en, pt, art] of edition) {
    equal(artName({ path: 'x', title: en }), art)
    equal(artName({ path: 'x', title: pt }), art)
    equal(artName({ path, title: 'Custom label' }), art)
  }
  equal(artName({ path: '03-weapons', title: 'Weapons' }), 'golden_order_greatsword_weapon')
  equal(artName({ path: 'wiki/ITENS', title: 'x' }), 'flask_of_crimson_tears')
})

Deno.test('other sections use the plain folder icon', () => {
  equal(artName({ path: '07-recipes', title: 'Recipes' }), undefined)
  equal(artName({ path: '2024', title: '2024' }), undefined)
  equal(artName({ path: 'constructor', title: 'constructor' }), undefined)
})
