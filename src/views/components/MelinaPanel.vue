<script setup lang="ts">
import ExplorationHints from './ExplorationHints.vue'
import MelinaHair from './MelinaHair.vue'
import MelinaPortrait from './MelinaPortrait.vue'
import { computed, ref, watch } from 'vue'
import {
  AlignLeft,
  Mic,
  MicOff,
  Minus,
  Phone,
  PhoneOff,
  Pin,
  PinOff,
  Volume2,
  X,
} from '@lucide/vue'
import { useOverlay } from '../composables/useOverlay'
import { useReveal } from '../composables/useReveal'
import { closeAssistant } from '../services/bridge'
import { useAnswerStyle } from '../composables/shared/useAnswerStyle'
import { useVoice } from '../composables/useVoice'
import { meterPercent, portrait, speechMouth } from '../utils/voice'
import blink from '../../../static/icons/melina/idle.png'
import speaking from '../../../static/icons/melina/speaking.png'
import base from '../../../static/icons/melina/listening.png'

const lang = localStorage.getItem('language') === 'en' ? 'en' : 'pt'
const t = (pt: string, en: string) => lang === 'pt' ? pt : en
const { native, pinned, pin, begin, move, end } = useOverlay()
const { revealed, reveal, conceal } = useReveal()
const choosing = ref(false)
const hairReady = ref(false)
const baseReady = ref(false)
const chooseLabel = t('Escolher assistente de voz', 'Choose voice assistant')
const googleNotice = t(
  'Antigravity experimental. O Google recebe áudio, histórico recente e resultados das ferramentas.',
  'Experimental Antigravity. Google receives audio, recent history and tool results.',
)
const { state, active, busy, start, stop, toggleMute, approveWorkspace } = useVoice()
const { style, choose, refresh } = useAnswerStyle()
const styleLabel = computed(() =>
  style.value === 'descriptive'
    ? t('Respostas descritivas. Mudar para moderadas', 'Descriptive answers. Switch to moderate')
    : t('Respostas moderadas. Mudar para descritivas', 'Moderate answers. Switch to descriptive')
)
function openChooser() {
  refresh()
  choosing.value = true
}
const pose = computed(() => state.value.status === 'idle' ? 'listening' : portrait(state.value))
const mouth = speechMouth()
const mouthOpen = ref(false)
watch(state, (value) => {
  mouthOpen.value = mouth(value, performance.now())
})
const muteLabel = computed(() =>
  state.value.muted
    ? t('Reativar microfone', 'Unmute microphone')
    : t('Silenciar microfone', 'Mute microphone')
)
const pinLabel = computed(() =>
  pinned.value ? t('Desafixar', 'Unpin') : t('Sempre no topo', 'Always on top')
)
const notice = t(
  'O Codex recebe áudio, histórico recente, dados consultados e, quando você pedir ajuda visual, uma captura do jogo.',
  'Codex receives audio, recent history, requested data and a game screenshot when you ask for visual help.',
)
</script>
<template>
  <section id="melina" @keydown.esc="choosing=false"
    :class="{native,revealed}" @pointerdown="begin" @pointermove="move"
    @lostpointercapture="end" @pointerup="end" @pointercancel="end" aria-label="Melina">
    <div class="melina-art" :style="{visibility:hairReady&&baseReady?'visible':'hidden'}"
      @pointerdown="choosing=false">
      <MelinaPortrait :src="base" class="shown melina-base" @ready="baseReady=true" />
      <MelinaPortrait :src="blink" class="melina-eyelid"
        :class="{shown:pose==='idle','melina-blink':pose!=='idle'}" />
      <MelinaPortrait :src="speaking" class="melina-lips" :class="{shown:mouthOpen}" />
      <MelinaHair :src="base" @ready="hairReady=true" />
      <div class="melina-hit" @pointerenter="reveal" @pointerleave="conceal"></div>
    </div>
    <div class="melina-tools" @pointerenter="reveal" @pointerleave="conceal">
      <button :aria-pressed="pinned" :title="pinLabel" :aria-label="pinLabel"
        @click="pin"><Pin v-if="pinned"/><PinOff v-else/></button>
      <button
        :title="t('Fechar e encerrar','Close and end call')"
        :aria-label="t('Fechar e encerrar','Close and end call')"
        @click="closeAssistant"><X/></button>
    </div>
    <div v-if="native" class="melina-resize" aria-hidden="true"
      @pointerenter="reveal" @pointerleave="conceal"></div>
    <p v-if="state.error" role="alert">{{ state.error }}</p>
    <div class="melina-actions">
      <ExplorationHints :choosing="choosing" :state="state" :lang="lang" />
      <template v-if="!active">
        <button v-if="!choosing" class="provider-toggle" :title="chooseLabel"
          :aria-label="chooseLabel" @click="openChooser"><Phone/></button>
        <template v-else>
          <button class="call codex" :disabled="busy"
            :title="'ChatGPT · Codex — '+notice"
            :aria-label="t('Chamar com ChatGPT (Codex)','Call with ChatGPT (Codex)')"
            :aria-description="notice"
            @click="choosing=false; start(lang,'codex',style)"><i aria-hidden="true"/></button>
          <button class="call antigravity" :disabled="busy" :title="googleNotice"
            :aria-label="t('Chamar com Antigravity','Call with Antigravity')"
            :aria-description="googleNotice"
            @click="choosing=false; start(lang,'antigravity',style)"><img src="../../../static/icons/melina/antigravity.svg" width="22" height="22" alt="" /></button>
          <button class="answer-style" :aria-pressed="style==='descriptive'"
            :title="styleLabel" :aria-label="styleLabel"
            @click="choose(style==='descriptive'?'moderate':'descriptive')"><AlignLeft v-if="style==='descriptive'"/><Minus v-else/></button>
          <button class="dismiss" :aria-label="t('Fechar seletor','Close chooser')"
            @click="choosing=false"><X/></button>
        </template>
      </template>
      <template v-else>
        <template v-if="state.trustRequest">
          <p
            role="alert">{{t('O Antigravity pede permissão para ler, editar e executar arquivos na pasta temporária da Melina.', 'Antigravity asks to read, edit and execute files in Melina’s temporary folder.')}} <small>{{ state.trustRequest }}</small></p>
          <button class="trust" :disabled="busy"
            @click="approveWorkspace">{{ t('Confiar na pasta', 'Trust folder') }}</button>
        </template>
        <span v-else-if="state.status==='connecting'"
          role="status">{{ t('Conectando…', 'Connecting…') }}</span>
        <template v-else>
          <button :disabled="busy" :aria-pressed="state.muted" :title="muteLabel"
            :aria-label="muteLabel"
            @click="toggleMute"><MicOff v-if="state.muted"/><Mic v-else/></button>

          <div class="melina-meter" role="meter"
            :aria-label="t('Microfone','Microphone')"
            :aria-valuenow="meterPercent(state.inputLevel)" aria-valuemin="0"
            aria-valuemax="100"><i :style="{width:meterPercent(state.inputLevel)+'%'}"/></div>
          <div class="melina-meter output" role="meter"
            :aria-label="t('Voz da Melina','Melina voice')"
            :aria-valuenow="meterPercent(state.outputLevel)" aria-valuemin="0"
            aria-valuemax="100"><i :style="{width:meterPercent(state.outputLevel)+'%'}"/></div>
          <Volume2 class="melina-speaker" :class="{active:state.speaking}" />
        </template>
        <button class="hangup" :disabled="busy" :title="t('Encerrar','End call')"
          :aria-label="t('Encerrar','End call')" @click="stop()"><PhoneOff/></button>
      </template>
    </div>
  </section>
</template>
