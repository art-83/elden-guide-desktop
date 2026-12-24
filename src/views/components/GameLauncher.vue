<script setup lang="ts">
import { computed } from 'vue'
import { FolderOpen, Play, Square } from '@lucide/vue'
import { useGameLauncher } from '../composables/useGameLauncher'
import { useWiki } from '../composables/shared/useWiki'
import { canLaunch, canStop, launchLabel, needsDirectory } from '../utils/game'
const { lang, t } = useWiki()
const { state, invalidDirectory, stopFailed, toggle, chooseDirectory } = useGameLauncher()
const label = computed(() => launchLabel(state.value, lang.value))
const stoppable = computed(() => canStop(state.value))
const stopLabel = computed(() => t('Parar jogo', 'Stop game'))
const hint = computed(() => {
  if (stoppable.value) {
    return t(
      'Parar jogo · pode perder progresso não salvo',
      'Stop game · unsaved progress may be lost',
    )
  }
  if (state.value.status === 'running') return t('Carregando beacons…', 'Loading beacons…')
  if (state.value.status === 'external') {
    return t('Aberto fora do launcher', 'Opened outside the launcher')
  }
  return canLaunch(state.value)
    ? t(
      'Abre offline, com beacons e um save separado',
      'Opens offline with beacons and a separate save',
    )
    : label.value
})
</script>
<template>
  <div class="launcher" v-if="state.status !== 'unavailable'">
    <p v-if="needsDirectory(state) && invalidDirectory" role="alert">
      {{ t('eldenring.exe não encontrado nessa pasta', 'eldenring.exe not found in that folder') }}
    </p>
    <p v-if="stoppable && stopFailed"
      role="alert">{{ t('O jogo continua aberto. Verifique a confirmação no jogo ou se há um personagem ativo.', 'Game still running. Check for a prompt in the game or an active character.') }}</p>
    <button v-if="needsDirectory(state)" @click="chooseDirectory"><FolderOpen />{{ label }}</button>
    <button v-else :disabled="!canLaunch(state) && !stoppable" :class="{stoppable}" :title="hint"
      :aria-label="stoppable?stopLabel:label" @click="toggle">
      <Square v-if="stoppable || state.status==='stopping'" class="play" />
      <Play v-else class="play" />
      <span class="launch-caption">
        <span aria-hidden="true">{{ t('Jogar Elden Ring', 'Play Elden Ring') }}</span>
        <span role="status">{{ label }}</span>
        <span v-if="stoppable" class="stop-label">{{ stopLabel }}</span>
      </span>
    </button>
  </div>
</template>
