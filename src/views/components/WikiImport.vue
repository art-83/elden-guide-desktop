<script setup lang="ts">
import { computed } from 'vue'
import { FileUp, FolderOpen } from '@lucide/vue'
import ModalDialog from './ModalDialog.vue'
import type { InstallProgress } from '../types/wiki'
import type { WikiSource } from '../services/wiki'
import { useWiki } from '../composables/shared/useWiki'
import { fileSize } from '../utils/size'
const props = defineProps<{ busy: boolean; failure: string; progress?: InstallProgress }>()
const emit = defineEmits<{ install: [source: WikiSource] }>()
const { t, lang } = useWiki()
const stage = computed(() => {
  switch (props.progress?.stage) {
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
  props.progress?.total ? Math.floor(props.progress.done / props.progress.total * 100) : undefined
)
</script>
<template>
  <div class="library-actions">
    <button :disabled="busy"
      @click="emit('install', 'file')"><FileUp /><span>{{ t('Importar arquivo', 'Import file') }}
      <small>{{ t('Banco .sqlite, pacote ou pasta em .zip', '.sqlite database, package or zipped folder') }}</small></span></button>
    <button :disabled="busy"
      @click="emit('install', 'folder')"><FolderOpen /><span>{{ t('Importar pasta', 'Import folder') }}
      <small>{{ t('Qualquer árvore com HTML, Markdown ou texto', 'Any tree with HTML, Markdown or text') }}</small></span></button>
  </div>
  <p v-if="failure"
    role="alert">{{ t('Não foi possível concluir.', 'The operation failed.') }} <small>{{ failure }}</small></p>
  <ModalDialog :open="!!progress" locked :title="t('Importando wiki', 'Importing wiki')">
    <template v-if="progress">
      <p
        class="import-stage"><span role="status">{{ stage.text }}…</span><b v-if="percent !== undefined">{{ percent }}%</b></p>
      <progress :value="percent" max="100" :aria-label="stage.text"></progress>
      <small>{{ t('Etapa', 'Step') }} {{ stage.step }} {{ t('de', 'of') }} 3<template v-if="progress.stage === 'copying' && progress.total"> · {{ fileSize(progress.done, lang) }} {{ t('de', 'of') }} {{ fileSize(progress.total, lang) }}</template></small>
    </template>
  </ModalDialog>
</template>
