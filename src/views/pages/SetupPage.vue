<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Check, Download, FolderOpen } from '@lucide/vue'
import AssistantSetup from '../components/AssistantSetup.vue'
import WikiImport from '../components/WikiImport.vue'
import { useSetup } from '../composables/useSetup'
import { useWikiLibrary } from '../composables/useWikiLibrary'
import { useWiki } from '../composables/shared/useWiki'
import type { Assistant } from '../types/setup'
import { pendingStep, saveStep } from '../utils/setup'
import { fileSize } from '../utils/size'

const { t, lang, build, go } = useWiki()
const { busy, failure: importFailure, progress: importProgress, install: importWiki } =
  useWikiLibrary()
const {
  state,
  progress,
  failure,
  checks,
  choosing,
  invalidDirectory,
  load,
  check,
  install,
  cancel,
  chooseDirectory,
} = useSetup()
const assistants: Assistant[] = ['codex', 'antigravity']
const step = ref(pendingStep() ?? 0)
const titles = computed(() => [
  'Wiki',
  t('Abrir o jogo', 'Launch the game'),
  'Melina',
  t('Resumo', 'Summary'),
])
const last = computed(() => step.value === titles.value.length - 1)
const ready = (name: Assistant) => {
  const result = checks[name]
  return typeof result === 'object' && result.status === 'ready'
}
const testing = computed(() =>
  assistants.some((name) => !checks[name] || checks[name] === 'checking')
)
const done = computed(() => [
  !!build.value,
  !!state.value?.launcher && state.value.beacons && state.value.game,
  assistants.some(ready) && !!state.value?.audio,
])
const summary = computed(() => [
  {
    ready: done.value[0],
    pending: false,
    text: t('Artigos e busca por palavras', 'Articles and keyword search'),
  },
  {
    ready: done.value[1],
    pending: false,
    text: t(
      'Abrir o Elden Ring pelo app, com beacons',
      'Launch Elden Ring from the app with beacons',
    ),
  },
  {
    ready: done.value[2],
    pending: testing.value,
    text: t('Conversar com a Melina', 'Talk to Melina'),
  },
])
const percent = computed(() =>
  progress.value?.total ? Math.floor(progress.value.done / progress.value.total * 100) : undefined
)
function finish() {
  saveStep('done')
  go({})
}
watch(step, (value) => {
  saveStep(value)
  if (value >= 2) { for (const name of assistants) if (!checks[name]) check(name) }
}, { immediate: true })
onMounted(load)
</script>
<template>
  <div class="directory library setup">
    <h1>{{ t('Configuração inicial', 'Initial setup') }}</h1>
    <ol class="setup-steps">
      <li v-for="(title, index) in titles" :key="index">
        <button :aria-current="index === step ? 'step' : undefined" :disabled="busy || !!progress"
          @click="step = index"><i><Check v-if="done[index]" /><template v-else>{{ index + 1 }}</template></i>{{ title }}</button>
      </li>
    </ol>
    <template v-if="step === 0">
      <p>{{ t('A wiki traz os artigos, o mapa e as imagens. Importe a sua para começar.', 'The wiki has the articles, the map and the images. Import yours to begin.') }}</p>
      <p v-if="build"
        class="setup-ok"><Check />{{ t('Você já tem uma wiki em uso.', 'You already have a wiki in use.') }}</p>
      <WikiImport :busy="busy" :failure="importFailure" :progress="importProgress"
        @install="importWiki" />
    </template>
    <template v-else-if="step === 1">
      <p>{{ t('O me3 abre o Elden Ring com os beacons da Melina, sem alterar a pasta do jogo. O jogo abre offline e usa um save separado.', 'me3 opens Elden Ring with Melina’s beacons and leaves the game folder untouched. The game opens offline with a separate save.') }}</p>
      <p
        v-if="state && !state.beacons">{{ t('Esta versão do app foi criada sem a biblioteca de beacons, então ainda não abre o jogo.', 'This build of the app lacks the beacon library, so it cannot launch the game yet.') }}</p>
      <p v-if="state?.launcher"
        class="setup-ok"><Check />{{ t('O me3 está instalado.', 'me3 is installed.') }}</p>
      <template v-else-if="progress">
        <p
          class="import-stage"><span role="status">{{ t('Baixando e verificando…', 'Downloading and verifying…') }}</span><b v-if="percent !== undefined">{{ percent }}%</b></p>
        <progress :value="percent" max="100"
          :aria-label="t('Baixando me3', 'Downloading me3')"></progress>
        <button class="setup-action" @click="cancel">{{ t('Cancelar', 'Cancel') }}</button>
      </template>
      <button v-else-if="state?.launcherSize" class="setup-action"
        @click="install"><Download />{{ t('Instalar o me3', 'Install me3') }} · {{ fileSize(state.launcherSize, lang) }}</button>
      <p v-if="failure"
        role="alert">{{ t('Não foi possível instalar.', 'The installation failed.') }} <small>{{ failure }}</small></p>
    </template>
    <template v-if="step === 1 && state">
      <p v-if="state.game"
        class="setup-ok"><Check />{{ t('O Elden Ring foi encontrado.', 'Elden Ring was found.') }}</p>
      <template v-else>
        <p>{{ t('O Elden Ring não foi encontrado nas bibliotecas da Steam. Selecione a pasta do jogo, que contém a pasta Game e o arquivo eldenring.exe.', 'Elden Ring was not found in your Steam libraries. Select the game folder, which holds the Game folder with eldenring.exe.') }}</p>
        <p v-if="invalidDirectory"
          role="alert">{{ t('eldenring.exe não encontrado nessa pasta. Escolha outra.', 'eldenring.exe not found in that folder. Choose another one.') }}</p>
        <button class="setup-action" :disabled="choosing"
          @click="chooseDirectory"><FolderOpen />{{ t('Selecionar a pasta do jogo', 'Select the game folder') }}</button>
      </template>
    </template>
    <template v-if="step === 2">
      <p>{{ t('A Melina usa o Codex, da OpenAI, ou o Antigravity, do Google. Basta um deles, com a sua conta. O Codex também escreve as respostas do chat de texto.', 'Melina uses Codex from OpenAI or Antigravity from Google. One is enough, with your own account. Codex also writes the text chat answers.') }}</p>
      <AssistantSetup v-for="name in assistants" :key="name" :assistant="name"
        :platform="state?.platform ?? ''" :check="checks[name]" @test="check(name)" />
      <p
        v-if="state && !state.audio">{{ t('Falta o áudio das chamadas: instale os comandos parec e pacat. O pacote se chama pulseaudio-utils no Ubuntu, Debian e Fedora, e libpulse no Arch.', 'Call audio is missing: install the parec and pacat commands. The package is pulseaudio-utils on Ubuntu, Debian and Fedora, and libpulse on Arch.') }}</p>
    </template>
    <template v-if="last">
      <ul class="setup-summary">
        <li v-for="(item, index) in summary" :key="index" :class="{ ready: item.ready }">
          <i><Check v-if="item.ready" /></i><span>{{ item.text }}</span>
          <small v-if="item.pending">{{ t('Testando…', 'Testing…') }}</small>
          <button v-else-if="!item.ready" @click="step = index">{{ t('Configurar', 'Set up') }}</button>
        </li>
      </ul>
      <p>{{ t('Você pode voltar aqui quando quiser, pelo menu lateral.', 'You can come back here at any time from the sidebar.') }}</p>
    </template>
    <div class="modal-actions">
      <button v-if="step" :disabled="busy || !!progress"
        @click="step--">{{ t('Voltar', 'Back') }}</button>
      <button v-if="last" class="primary" @click="finish">{{ t('Concluir', 'Finish') }}</button>
      <button v-else :class="{ primary: done[step] }" :disabled="busy || !!progress"
        @click="step++">{{ done[step] ? t('Continuar', 'Continue') : t('Pular', 'Skip') }}</button>
    </div>
  </div>
</template>
