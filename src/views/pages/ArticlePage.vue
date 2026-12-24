<script setup lang="ts">
import { useWiki } from '../composables/shared/useWiki'
import { Star } from '@lucide/vue'
import Dropdown from '../components/Dropdown.vue'
import WikiSection from '../components/WikiSection.vue'
const {
  article,
  page,
  stars,
  favorites,
  favorite,
  activeSection,
  t,
  sectionOptions,
  open,
  reader,
  current,
} = useWiki()
</script>
<template>
  <div class="reader" v-if="article && page">
    <div class="paper">
      <div class="article-head">
        <h1>{{ article.title }}</h1>
        <button
          :aria-pressed="stars.has(page.id)"
          :title="favorites"
          @click="favorite(page.id)"
        >
          <Star :fill="stars.has(page.id) ? 'currentColor' : 'none'" />
        </button>
      </div>
      <Dropdown :model-value="activeSection" :label="t('Seção','Section')"
        :options="sectionOptions"
        @update:model-value="open(page.id,$event)" />
      <WikiSection ref="reader" :key="article.pageId" :article="article" @navigate="open" />
    </div>
    <div class="section-list">
      <div class="label">{{ t('Nesta página', 'On this page') }}</div>
      <button
        v-for="s in article.sections"
        :key="s.section"
        :class="{ active: s.section === activeSection }"
        @click="open(current.id!, s.section)"
      >
      {{ s.title }}
    </button>
    </div>
  </div>
</template>
