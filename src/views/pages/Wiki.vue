<script setup lang="ts">
import { watch } from 'vue'
import MelinaPage from './MelinaPage.vue'
import MelinaButton from '../components/MelinaButton.vue'
import { provideWiki } from '../composables/shared/useWiki'
import WikiSidebar from '../components/WikiSidebar.vue'
import GameLauncher from '../components/GameLauncher.vue'
import WikiHeader from '../components/WikiHeader.vue'
import ProfilePage from './ProfilePage.vue'
import LibraryPage from './LibraryPage.vue'
import SetupPage from './SetupPage.vue'
import { opensSetup, pendingStep } from '../utils/setup'
import MapPage from './MapPage.vue'
import ArticlePage from './ArticlePage.vue'
import HomePage from './HomePage.vue'
import CategoryPage from './CategoryPage.vue'
import SearchPage from './SearchPage.vue'
import FavoritesPage from './FavoritesPage.vue'
const {
  go,
  build,
  sidebar,
  track,
  content,
  query,
  loading,
  error,
  t,
  render,
  page,
  current,
  isHome,
} = provideWiki()
const stop = watch(loading, (busy) => {
  if (busy) return
  stop()
  if (isHome.value && opensSetup(pendingStep(), !!build.value)) go({ setup: true })
}, { flush: 'post' })
</script>
<template>
  <MelinaPage v-if="current.melina" />
  <div v-else class="workspace">
    <button v-if="sidebar" class="shade" aria-label="Close" @click="sidebar = false"></button>
    <WikiSidebar v-if="sidebar" />
    <div class="pane">
      <WikiHeader />
      <main @tabchange="track" ref="content" @scroll.passive="track" @click="query = ''">
        <ProfilePage v-if="current.profile" />
        <LibraryPage v-else-if="current.library" />
        <SetupPage v-else-if="current.setup" />
        <div v-else-if="loading" class="notice">{{ t('Carregando…', 'Loading…') }}</div>
        <div v-else-if="error" class="notice">
        {{ error }}<button @click="render(true)">{{ t('Tentar novamente', 'Retry') }}</button>
        <button v-if="!build" @click="go({ library: true })">{{ t('Gerenciar wikis', 'Manage wikis') }}</button>
      </div>
        <MapPage v-else-if="page?.id===20769" />
        <ArticlePage v-else-if="page" />
        <FavoritesPage v-else-if="current.favorites" />
        <SearchPage v-else-if="current.search" />
        <HomePage v-else-if="isHome" />
        <CategoryPage v-else />
      </main>
    </div>
    <div v-if="!current.setup" class="launcher-controls">
      <MelinaButton />
      <GameLauncher />
    </div>
  </div>
</template>
