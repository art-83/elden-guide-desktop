<script setup lang="ts">
import { useWiki } from '../composables/shared/useWiki'
import WikiAtlas from '../components/WikiAtlas.vue'
import ArticlePage from './ArticlePage.vue'
const { cursor, current, lang, tree, open } = useWiki()
</script>
<template>
  <WikiAtlas :key="cursor" :target="current.mapTarget"
    :language="lang" :pages="tree.pages" @open="open" />
  <ArticlePage />
</template>
