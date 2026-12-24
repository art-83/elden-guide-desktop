<script setup lang="ts">
import { useWiki } from '../composables/shared/useWiki'
import ArticleList from '../components/ArticleList.vue'
import CategoryCards from '../components/CategoryCards.vue'
const { tree, path } = useWiki()
</script>
<template>
  <div class="directory">
    <h1>{{ tree.categories.get(path)?.title }}</h1>
    <CategoryCards />
    <ArticleList />
  </div>
</template>
