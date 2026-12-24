<script setup lang="ts">
import { computed, onMounted, shallowRef } from 'vue'
import { Database, FileUp, FolderOpen, Trash2 } from '@lucide/vue'
import ModalDialog from '../components/ModalDialog.vue'
import type { Edition } from '../types/wiki'
import { useWiki } from '../composables/shared/useWiki'
import { useWikiLibrary } from '../composables/useWikiLibrary'
const { t, lang } = useWiki()
const { editions, busy, failure, progress, load, install, activate, remove } = useWikiLibrary()
const size = (bytes: number) =>
  (bytes / (bytes < 1e9 ? 1e6 : 1e9)).toLocaleString(lang.value, { maximumFractionDigits: 1 }) +
  (bytes < 1e9 ? ' MB' : ' GB')
const removing = shallowRef<Edition>()
const name = (e: Edition) => e.title.replace(/ · English$/, '') || e.id
async function confirmRemoval() {
  if (!removing.value) return
  await remove(removing.value.id)
  removing.value = undefined
}
const stage = computed(() => {
  switch (progress.value?.stage) {
    case 'copying':
      return { step: 1, text: t('Copiando arquivo', 'Copying file') }
    case 'building':
      return { step: 1, text: t('Lendo páginas', 'Reading pages') }
    case 'checking':
      return { step: 2, text: t('Verificando conteúdo', 'Checking content') }
    default:
      return { step: 3, text: t('Finalizando', 'Finishing') }
  }
})
const percent = computed(() =>
  progress.value?.total ? Math.floor(progress.value.done / progress.value.total * 100) : undefined
)
onMounted(load)
</script>
<template>
  <div class="directory library">
    <h1>{{ t('Gerenciar wikis', 'Manage wikis') }}</h1>
    <div class="library-actions">
      <button :disabled="busy"
        @click="install('file')"><FileUp /><span>{{ t('Importar arquivo', 'Import file') }}
        <small>{{ t('Banco .sqlite, pacote ou pasta em .zip', '.sqlite database, package or zipped folder') }}</small></span></button>
      <button :disabled="busy"
        @click="install('folder')"><FolderOpen /><span>{{ t('Importar pasta', 'Import folder') }}
        <small>{{ t('Qualquer árvore com HTML, Markdown ou texto', 'Any tree with HTML, Markdown or text') }}</small></span></button>
    </div>
    <p v-if="busy && !progress && !removing" role="status">{{ t('Aguarde…', 'Please wait…') }}</p>
    <p v-if="failure"
      role="alert">{{ t('Não foi possível concluir.', 'The operation failed.') }} <small>{{ failure }}</small></p>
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
    <ModalDialog :open="!!progress" locked :title="t('Importando wiki', 'Importing wiki')">
      <template v-if="progress">
        <p
          class="import-stage"><span role="status">{{ stage.text }}…</span><b v-if="percent !== undefined">{{ percent }}%</b></p>
        <progress :value="percent" max="100" :aria-label="stage.text"></progress>
        <small>{{ t('Etapa', 'Step') }} {{ stage.step }} {{ t('de', 'of') }} 3<template v-if="progress.stage === 'copying' && progress.total"> · {{ size(progress.done) }} {{ t('de', 'of') }} {{ size(progress.total) }}</template></small>
      </template>
    </ModalDialog>
  </div>
</template>
