<script setup lang="ts">
import { computed, ref } from 'vue'
import { Check, Copy, ExternalLink, RefreshCw } from '@lucide/vue'
import { copyText, openPage } from '../services/bridge'
import type { Assistant, AssistantCheck } from '../types/setup'
import { assistantGuide } from '../utils/setup'
import { useWiki } from '../composables/shared/useWiki'
const props = defineProps<
  { assistant: Assistant; platform: string; check?: AssistantCheck | 'checking' }
>()
const emit = defineEmits<{ test: [] }>()
const { t } = useWiki()
const guide = computed(() => assistantGuide(props.assistant, props.platform))
const checking = computed(() => !props.check || props.check === 'checking')
const result = computed(() => typeof props.check === 'object' ? props.check : undefined)
const label = computed(() => {
  switch (result.value?.status) {
    case 'ready':
      return t('Funcionando', 'Working')
    case 'missing':
      return t('Não instalado', 'Not installed')
    case 'signed_out':
      return t('Sem conta conectada', 'Not signed in')
    case 'failed':
      return t('Não respondeu', 'Not responding')
    default:
      return t('Testando…', 'Testing…')
  }
})
const steps = computed(() => {
  const terminal = props.platform === 'windows' ? 'PowerShell' : t('terminal', 'terminal')
  const install = {
    text: t(`Abra o ${terminal} e rode:`, `Open ${terminal} and run:`),
    command: guide.value.install,
  }
  const login = {
    text: t('Conecte sua conta. O navegador vai abrir:', 'Sign in. Your browser will open:'),
    command: guide.value.login,
  }
  switch (result.value?.status) {
    case 'missing':
    case 'failed':
      return [install, login]
    case 'signed_out':
      return [login]
    default:
      return []
  }
})
const copied = ref('')
async function copy(command: string) {
  copied.value = await copyText(command) ? command : ''
}
</script>
<template>
  <section class="setup-card">
    <div class="setup-card-head">
      <h3>{{ guide.name }}<small v-if="assistant === 'antigravity'">{{ t('experimental', 'experimental') }}</small></h3>
      <span class="setup-status" :class="result?.status"
        role="status">{{ label }}<template v-if="result?.version"> · {{ result.version }}</template></span>
      <button :disabled="checking"
        @click="emit('test')"><RefreshCw />{{ t('Testar', 'Test') }}</button>
    </div>
    <ol v-if="steps.length">
      <li v-for="step in steps" :key="step.command">
        {{ step.text }}
        <span class="setup-command"><code>{{ step.command }}</code>
        <button :title="t('Copiar', 'Copy')" :aria-label="t('Copiar', 'Copy') + ' ' + step.command"
          @click="copy(step.command)"><Check v-if="copied === step.command" /><Copy v-else /></button></span>
      </li>
      <li>{{ t('Volte aqui e clique em Testar.', 'Come back here and select Test.') }}</li>
    </ol>
    <button v-if="steps.length" class="setup-link"
      @click="openPage(guide.docs)"><ExternalLink />{{ t('Abrir a documentação oficial', 'Open the official documentation') }}</button>
  </section>
</template>
