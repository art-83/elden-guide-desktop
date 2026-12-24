export type Language = 'pt' | 'en'
export type Page = { id: number; title: string; category: string; section: string }
export type Category = { path: string; title: string; parent: string }
export type Catalog = { build: string; categories: Category[]; pages: Page[] }
export type Edition = {
  id: string
  title: string
  pages: number
  vectors: boolean
  size: number
  current: boolean
}
export type InstallProgress = {
  stage: '' | 'copying' | 'building' | 'checking' | 'installing'
  done: number
  total: number
}
export type Article = {
  mapTargets?: string[]
  pageId: number
  revision: number
  title: string
  html: string
  section: string
  sections: { section: string; title: string }[]
}
export type Location = {
  profile?: boolean
  melina?: boolean
  library?: boolean
  setup?: boolean
  slot?: number
  mapTarget?: string
  folder?: string
  id?: number
  section?: string
  favorites?: boolean
  search?: string
}
