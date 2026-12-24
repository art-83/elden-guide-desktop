<script setup lang="ts">
import { useWiki } from '../composables/shared/useWiki'
import ArticleList from '../components/ArticleList.vue'
const { current } = useWiki()
</script>
<template>
  <div class="directory">
    <h1>“{{ current.search }}”</h1>
    <ArticleList />
  </div>
</template>
