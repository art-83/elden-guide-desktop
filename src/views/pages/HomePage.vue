<script setup lang="ts">
import { useWiki } from '../composables/shared/useWiki'
import ArticleList from '../components/ArticleList.vue'
import CategoryCards from '../components/CategoryCards.vue'
const { t, tree, lang, folders } = useWiki()
</script>
<template>
  <section class="hero">
    <div class="eyebrow"><span></span>{{ t('Enciclopédia', 'Encyclopedia') }}</div>
    <h1>{{ t('Wiki de Elden Ring', 'Elden Ring Wiki') }}</h1>
    <p>
    {{ tree.pages.size.toLocaleString(lang) }} {{ t('artigos', 'articles') }} <b>·</b>
    {{ folders.length }} {{ t('categorias', 'categories') }}
  </p>
  </section>
  <div class="directory">
    <CategoryCards />
    <ArticleList />
  </div>
</template>
