<script setup lang="ts">
import { useWiki } from '../composables/shared/useWiki'
import {
  ArrowRight,
  BookOpen,
  ChevronLeft,
  ChevronRight,
  FileText,
  Globe,
  PanelLeft,
  Search,
  X,
} from '@lucide/vue'

const {
  sidebar,
  t,
  cursor,
  history,
  move,
  go,
  crumbs,
  current,
  page,
  favorites,
  home,
  search,
  input,
  query,
  results,
  open,
  tree,
  change,
  lang,
} = useWiki()
</script>
<template>
  <header>
    <button :title="t('Menu lateral', 'Sidebar')" @click="sidebar = !sidebar">
      <PanelLeft />
    </button>
    <button :disabled="!cursor" :title="t('Voltar', 'Back')" @click="move(-1)">
      <ChevronLeft />
    </button>
    <button
      :disabled="cursor === history.length - 1"
      :title="t('Avançar', 'Forward')"
      @click="move(1)"
    >
      <ChevronRight />
    </button>
    <div class="trail">
      <button @click="go({})"><BookOpen />Wiki</button>
      <template v-for="c in crumbs.slice(-2)" :key="c.path"
      ><ChevronRight /><button :title="c.title" @click="go({ folder: c.path })">
        <span>{{ c.title }}</span>
      </button></template>
      <template v-if="!current.folder"
      ><ChevronRight /><span :title="page?.title">{{ current.profile ? t('Meu Perfil','My Profile') : current.library ? t('Gerenciar wikis','Manage wikis') : current.setup ? t('Configuração inicial','Initial setup') : page?.title ?? (current.favorites ? favorites : (current.search ?? home)) }}</span></template>
    </div>
    <div class="finder">
      <form @submit.prevent="search">
      <Search /><input
        ref="input"
        v-model="query"
        :placeholder="t('Buscar na wiki', 'Search wiki')"
        :aria-label="t('Buscar por título', 'Search by title')"
      /><button v-if="query" type="button" @click="query = ''"><X /></button
      ><kbd v-else>Ctrl K</kbd>
    </form>
      <div v-if="query.trim()" class="matches">
        <button v-for="p in results.slice(0, 8)" :key="p.id" @click="open(p.id)">
        <FileText /><span>{{ p.title }}</span
        ><small>{{ tree.categories.get(p.category)?.title }}</small>
      </button>
        <button v-if="results.length" @click="search">
        {{ t('Ver resultados', 'View results') }} ({{ results.length }})<ArrowRight />
      </button>
        <p v-else>{{ t('Nenhum título encontrado', 'No titles found') }}</p>
      </div>
    </div>
    <button
      class="language"
      :title="t('Switch to English', 'Mudar para português')"
      @click="change"
    >
    <Globe />{{ lang.toUpperCase() }}
  </button>
  </header>
</template>
