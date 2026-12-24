<script setup lang="ts">
import { onMounted, shallowRef } from 'vue'
import { Database, Trash2 } from '@lucide/vue'
import ModalDialog from '../components/ModalDialog.vue'
import WikiImport from '../components/WikiImport.vue'
import { fileSize } from '../utils/size'
import type { Edition } from '../types/wiki'
import { useWiki } from '../composables/shared/useWiki'
import { useWikiLibrary } from '../composables/useWikiLibrary'
const { t, lang } = useWiki()
const { editions, busy, failure, progress, load, install, activate, remove } = useWikiLibrary()
const size = (bytes: number) => fileSize(bytes, lang.value)
const removing = shallowRef<Edition>()
const name = (e: Edition) => e.title.replace(/ · English$/, '') || e.id
async function confirmRemoval() {
  if (!removing.value) return
  await remove(removing.value.id)
  removing.value = undefined
}
onMounted(load)
</script>
<template>
  <div class="directory library">
    <h1>{{ t('Gerenciar wikis', 'Manage wikis') }}</h1>
    <WikiImport :busy="busy" :failure="failure" :progress="progress" @install="install" />
    <p v-if="busy && !progress && !removing" role="status">{{ t('Aguarde…', 'Please wait…') }}</p>
    <h2>{{ t('Escolha a wiki', 'Choose a wiki') }}</h2>
    <div v-for="e in editions" :key="e.id" class="entry edition">
      <Database />
      <span>{{ name(e) }}<small>{{ e.pages.toLocaleString(lang) }} {{ t('artigos', 'articles') }} · {{ size(e.size) }}{{ e.vectors ? t(' · busca semântica', ' · semantic search') : '' }}</small></span>
      <div class="edition-actions">
        <b v-if="e.current">{{ t('Em uso', 'Active') }}</b>
        <button v-else :disabled="busy"
          @click="activate(e.id)">{{ t('Usar esta wiki', 'Use this wiki') }}</button>
        <button :disabled="busy" :title="t('Remover', 'Remove')"
          :aria-label="t('Remover', 'Remove') + ' ' + e.title"
          @click="removing = e"><Trash2 /></button>
      </div>
    </div>
    <p
      v-if="!busy && !failure && !editions.length">{{ t('Nenhuma wiki importada ainda.', 'No wiki imported yet.') }}</p>
    <ModalDialog :open="!!removing" :locked="busy" :title="t('Apagar wiki?', 'Delete wiki?')"
      @close="removing = undefined">
      <template v-if="removing">
        <p><b>{{ name(removing) }}</b> · {{ size(removing.size) }}</p>
        <p
          v-if="removing.current">{{ t('Esta é a wiki em uso. O app ficará sem wiki até você escolher ou importar outra.', 'This is the active wiki. The app will have no wiki until you choose or import another one.') }}</p>
        <p>{{ t('Não é possível desfazer.', 'This cannot be undone.') }}</p>
        <div class="modal-actions">
          <button autofocus :disabled="busy"
            @click="removing = undefined">{{ t('Cancelar', 'Cancel') }}</button>
          <button class="danger" :disabled="busy"
            @click="confirmRemoval">{{ busy ? t('Apagando…', 'Deleting…') : t('Apagar', 'Delete') }}</button>
        </div>
      </template>
    </ModalDialog>
  </div>
</template>
