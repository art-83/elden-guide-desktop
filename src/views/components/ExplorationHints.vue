<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { Compass, X } from '@lucide/vue'
import { type Exploration, exploration, type ExplorationMode } from '../services/voice'
import type { VoiceState } from '../types/voice'
const props = defineProps<{ choosing: boolean; state: VoiceState; lang: 'pt' | 'en' }>()
const t = (pt: string, en: string) => props.lang === 'pt' ? pt : en
const modes = {
  silent: t('Silencioso', 'Silent'),
  discreet: t('Discreto', 'Discreet'),
  assisted: t('Assistido', 'Assisted'),
}
const mode = ref<ExplorationMode>('silent')
const menu = ref(false)
const hint = ref<Exploration['suggestion']>()
const slots = ref<Exploration['characters']>([])
const slot = ref<number | null>(null)
const error = ref(false)
const busy = ref(false)
let revision = 0
let quietSince = Date.now()
let expiry = 0
let speaking = false
const interrupted = computed(() =>
  props.state.speaking || props.state.inputLevel > 0.23 || props.state.outputLevel > 0.1 ||
  props.state.status === 'connecting' || !!props.state.trustRequest
)
function cancel() {
  if (speaking) window.speechSynthesis?.cancel()
  speaking = false
}
function clear() {
  cancel()
  hint.value = undefined
  clearTimeout(expiry)
}
watch(
  [() => props.state.status, () => props.state.muted, interrupted, () => props.choosing],
  () => {
    if (props.choosing) menu.value = false
    quietSince = Date.now()
    cancel()
  },
)
const text = computed(() => {
  const p = hint.value
  if (!p) return ''
  const name = props.lang === 'pt' && p.translation ? p.translation : p.title
  const direction = props.lang === 'pt' ? p.direction.replace('W', 'O') : p.direction
  return t('Por perto', 'Nearby') + ' · ' + name + (direction ? ' (' + direction + ')' : '')
})
function speak() {
  if (
    mode.value !== 'assisted' || props.state.status !== 'connected' || props.state.muted ||
    interrupted.value
  ) return
  const synth = window.speechSynthesis
  if (!synth || synth.speaking || !window.SpeechSynthesisUtterance) return
  const voice = synth.getVoices().find((v) =>
    v.localService && v.lang.toLowerCase().startsWith(props.lang === 'pt' ? 'pt-br' : 'en')
  )
  if (!voice) return
  const utterance = new SpeechSynthesisUtterance(text.value.replace(/ \([A-Z]{1,2}\)$/, ''))
  utterance.voice = voice
  utterance.lang = voice.lang
  utterance.onend = utterance.onerror = () => {
    speaking = false
  }
  speaking = true
  synth.speak(utterance)
}
async function configure(next?: ExplorationMode) {
  const id = ++revision
  busy.value = true
  error.value = false
  clear()
  try {
    const result = await exploration(
      ...(next
        ? [next, ...(slot.value !== null && next !== 'silent' ? [{ slot: slot.value }] : [])]
        : []),
    )
    if (id !== revision) return
    mode.value = result.mode
    if (!next) {
      slots.value = result.characters ?? []
      slot.value = result.slot ?? (slots.value.length === 1 ? slots.value[0].slot : null)
    } else menu.value = false
  } catch {
    error.value = true
  } finally {
    if (id === revision) busy.value = false
  }
}
function toggle() {
  if (hint.value) {
    clear()
    return
  }
  menu.value = !menu.value
  if (menu.value) void configure()
}
let polling = false
async function poll() {
  if (polling || busy.value || mode.value === 'silent') return
  const id = revision
  polling = true
  const ready = () =>
    !props.choosing && !menu.value && !interrupted.value && Date.now() - quietSince > 15000
  try {
    const result = await exploration(ready())
    if (id !== revision) return
    mode.value = result.mode
    if (mode.value === 'silent') {
      clear()
      return
    }
    if (result.suggestion && ready()) {
      hint.value = result.suggestion
      expiry = window.setTimeout(clear, 14000)
      try {
        speak()
      } catch {
        speaking = false
      }
    }
  } catch {
    clear()
  } finally {
    polling = false
  }
}
const timer = window.setInterval(poll, 2500)
onUnmounted(() => {
  revision++
  clearInterval(timer)
  clear()
})
</script>
<template>
  <button v-if="!choosing" class="radar" :class="{enabled:mode!=='silent'}" :aria-expanded="menu"
    :title="t('Exploração','Exploration')+' · '+modes[mode]" @click="toggle"><Compass/></button>
  <div v-if="menu&&!choosing" class="radar-menu" @pointerdown.stop @keydown.esc="menu=false">
    <div>{{ t('Exploração', 'Exploration') }}<button :aria-label="t('Fechar','Close')" @click="menu=false"><X/></button></div>
    <select v-if="slots&&slots.length>1" v-model="slot" :aria-label="t('Personagem','Character')">
      <option disabled :value="null">{{ t('Escolha o personagem', 'Choose character') }}</option>
      <option v-for="c in slots" :key="c.slot" :value="c.slot">{{ c.name }} · {{ c.level }}</option>
    </select>
    <button v-for="(label,key) in modes" :key="key" :disabled="busy||(key!=='silent'&&slot===null)"
      :aria-pressed="key===mode" @click="configure(key)">{{ label }}</button>
    <small>{{error?t('Modo indisponível','Mode unavailable'):!slots?.length?t('Nenhum save disponível','No save available'):t('Discreto mostra avisos. Assistido também usa voz local em chamadas, se disponível.','Discreet shows hints. Assisted adds local speech during calls when available.')}}</small>
  </div>
  <button v-if="hint" class="hint" aria-live="polite" @click="clear">{{ text }}<X/></button>
</template>
<style scoped>
#melina .radar.enabled {
  color: #edcf91;
  background: #caa75526;
}
.radar-menu,
#melina .hint {
  position: absolute;
  bottom: 52px;
  left: 50%;
  transform: translateX(-50%);
  width: min(226px,94vw);
  background: #171916fa;
  border: 1px solid #aa976c77;
  border-radius: 12px;
  padding: 9px;
  color: #f0e6ce;
  max-height: calc(100dvh - 56px);
  overflow: auto;
  z-index: 3;
  line-height: 1.35;
  font-size: 13px;
  --wails-draggable: no-drag;
}
.radar-menu div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-left: 8px;
  color: #e8ca92;
}
#melina .radar-menu > button,
.radar-menu select {
  width: 100%;
  padding: 6px 8px;
  border-radius: 7px;
  justify-content: flex-start;
}
.radar-menu select {
  background: #292922;
}
.radar-menu [aria-pressed=true] {
  background: #d5b77924;
  color: #f2d49a;
}
.radar-menu small {
  display: block;
  color: #c3bdb1;
  margin: 6px;
}
#melina .hint {
  height: auto;
  overflow-wrap: anywhere;
}
</style>
