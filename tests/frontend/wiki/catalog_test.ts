import { findPages, indexCatalog } from '../../../src/views/utils/wiki/catalog.ts'

const pages = [
  { id: 1, title: 'Lâmina', category: '01-items/weapons', section: 'p1-s1' },
  { id: 2, title: 'Minha lâmina', category: '01-items', section: 'p2-s1' },
]

Deno.test('the tree rolls up article counts and skips empty categories', () => {
  const tree = indexCatalog({
    build: 'test',
    pages,
    categories: [
      { path: '01-items', parent: '.', title: '01 · Itens' },
      { path: '01-items/weapons', parent: '01-items', title: 'Armas' },
      { path: 'empty', parent: '.', title: 'Empty' },
    ],
  }, 'pt')
  const roots = tree.children.get('.')
  if (roots?.length !== 1 || roots[0].title !== 'Itens') throw Error('Unexpected root')
  if (tree.counts.get('01-items') !== 2) throw Error('Missing descendant')
  if (tree.entries.get('01-items')?.length !== 1) throw Error('Repeated descendants')
  if (tree.ancestors(pages[0].category).map((c) => c.title).join('/') !== 'Itens/Armas') {
    throw Error('Incorrect breadcrumb')
  }
})

Deno.test('title matching ignores accents and ranks prefixes first', () => {
  const results = findPages([...pages].reverse(), ' LAMINA ')
  if (results.length !== 2 || results[0].id !== 1) throw Error('Unexpected ranking')
  if (findPages(pages, ' ').length || findPages(pages, 'missing').length) {
    throw Error('Unexpected matches')
  }
})
