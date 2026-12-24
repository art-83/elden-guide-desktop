<script setup lang="ts">
import { useWiki } from '../composables/shared/useWiki'
import { ChevronRight, FileText } from '@lucide/vue'

const { entries, open, tree, t } = useWiki()
</script>
<template>
  <h2 v-if="entries.length">{{ t('Artigos', 'Articles') }} · {{ entries.length }}</h2>
  <button v-for="p in entries" :key="p.id" class="entry" @click="open(p.id)">
  <FileText />{{ p.title }}<small>{{ tree.categories.get(p.category)?.title }}</small
  ><ChevronRight />
  </button>
</template>
