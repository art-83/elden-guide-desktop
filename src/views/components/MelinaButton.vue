<script setup lang="ts">
import MelinaPortrait from './MelinaPortrait.vue'
import { ref } from 'vue'
import { useWiki } from '../composables/shared/useWiki'
import { openVoice } from '../services/voice'
import blink from '../../../static/icons/melina/idle.png'
import face from '../../../static/icons/melina/listening.png'
const { t } = useWiki()
const failed = ref(false)
async function open() {
  failed.value = false
  try {
    await openVoice()
  } catch {
    failed.value = true
  }
}
</script>
<template>
  <button class="melina-button" type="button" draggable="false" aria-label="Melina"
    :title="t('Abrir Melina','Open Melina')" @click="open">
    <MelinaPortrait :src="face" />
    <MelinaPortrait :src="blink" class="melina-blink" />
  </button>
  <p v-if="failed" class="melina-error"
    role="alert">{{ t('Não foi possível abrir a Melina.', 'Could not open Melina.') }}</p>
</template>
