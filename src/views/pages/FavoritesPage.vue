<script setup lang="ts">
import { useWiki } from '../composables/shared/useWiki'
import ArticleList from '../components/ArticleList.vue'
const { favorites, entries, t } = useWiki()
</script>
<template>
  <div class="directory">
    <h1>{{ favorites }}</h1>
    <ArticleList />
    <p v-if="!entries.length">
              {{
                t(
                  'Use a estrela em um artigo para salvá-lo aqui.',
                  'Star an article to save it here.',
                )
              }}
            </p>
  </div>
</template>
