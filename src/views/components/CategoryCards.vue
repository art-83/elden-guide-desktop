<script setup lang="ts">
import { useWiki } from '../composables/shared/useWiki'
import { ChevronRight, Folder } from '@lucide/vue'
import { icon } from '../utils/categoryArt'
const { folders, isHome, t, go, tree } = useWiki()
</script>
<template>
  <template v-if="folders.length">
    <h2 v-if="isHome">{{ t('Explorar categorias', 'Explore categories') }}</h2>
    <div class="cards">
      <button v-for="c in folders" :key="c.path" @click="go({ folder: c.path })">
      <img v-if="isHome && icon(c)" :src="icon(c)" alt="" /><Folder v-else />
      <div>
        {{ c.title }}<small
          >{{ tree.counts.get(c.path) }}
          {{ tree.counts.get(c.path) === 1 ? t('artigo', 'article') : t('artigos', 'articles') }}</small
        >
      </div>
      <ChevronRight />
    </button>
    </div>
  </template>
</template>
