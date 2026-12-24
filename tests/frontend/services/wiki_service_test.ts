import {
  fetchArticle,
  fetchAtlas,
  fetchCatalog,
} from '../../../src/views/services/wiki.ts'
import { formatArticle } from '../../../src/views/utils/wiki/article.ts'

Deno.test('wiki requests use the existing gateway contract and report a missing bridge', async () => {
  const host = globalThis as typeof globalThis & { go?: unknown }
  const calls: unknown[] = []
  try {
    await fetchCatalog('pt')
    throw Error('Expected rejection')
  } catch (e) {
    if (!(e instanceof Error) || e.message !== 'Wails') throw e
  }
  try {
    host.go = {
      functions: {
        FunctionInterface: {
          Execute(...args: unknown[]) {
            calls.push(args)
            return Promise.resolve({})
          },
        },
      },
    }
    await fetchCatalog('pt')
    await fetchAtlas('ashen')
    await fetchArticle('en', 'build', 1, 'p1-s1')
    const expected = [['wiki.catalog', [{ language: 'pt' }]], ['wiki.map', [{
      layer: 'ashen',
    }]], ['wiki.article', [{
      language: 'en',
      build: 'build',
      pageId: 1,
      section: 'p1-s1',
    }]]]
    if (JSON.stringify(calls) !== JSON.stringify(expected)) {
      throw Error('Incorrect bridge arguments')
    }
  } finally {
    delete host.go
  }
})
Deno.test('article formatting preserves link targets and source headings', () => {
  const source = {
    pageId: 1,
    title: 'Test',
    section: 'p1-s1',
    html: '',
    revision: 1,
    sections: [{ title: 'Test', section: 'p1-s1' }],
    mapTargets: ['ashen/1'],
  }
  const article = formatArticle(source, 'en')
  if (
    article.sections[0] === source.sections[0] ||
    article.mapTargets?.[0] !== 'ashen/1' ||
    article.sections[0].title !== 'Test'
  ) throw Error('Source changed')
})
