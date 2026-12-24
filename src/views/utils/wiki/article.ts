import type { Article, Language } from '../../types/wiki.ts'
import { characterName } from './localization/characterNames.ts'
import { sectionTitle } from './localization/dialogue.ts'
import { editorialTitle } from './localization/editorial.ts'
export function formatArticle(article: Article, language: Language): Article {
  const title = (value: string) =>
    language === 'pt' ? editorialTitle(characterName(article.pageId, value)) : value
  return {
    ...article,
    title: title(article.title),
    sections: article.sections.map((s) => ({
      ...s,
      title: sectionTitle(s.section, title(s.title), language === 'pt'),
    })),
  }
}
