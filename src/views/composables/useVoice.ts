import { computed, onUnmounted, ref, shallowRef } from 'vue'
import {
  confirmWorkspace,
  muteVoice,
  startVoice,
  stopVoice,
  voiceState,
} from '../services/voice.ts'
import type { Language } from '../types/wiki.ts'
import type { AnswerStyle, VoiceProvider, VoiceState } from '../types/voice.ts'

const idle: VoiceState = {
  status: 'idle',
  muted: false,
  speaking: false,
  inputLevel: 0,
  outputLevel: 0,
}

export function useVoice() {
  const state = shallowRef(idle)
  const busy = ref(false)
  const active = computed(() => ['connecting', 'connected'].includes(state.value.status))
  let timer: ReturnType<typeof setTimeout> | undefined
  let generation = 0
  let starting: Promise<void> | undefined

  async function stop() {
    if (!active.value) return
    ++generation
    clearTimeout(timer)
    busy.value = true
    try {
      await starting?.catch(() => {})
      await stopVoice()
      state.value = idle
    } catch (error) {
      state.value = { ...state.value, error: String(error) }
    } finally {
      busy.value = false
    }
  }

  async function poll(id: number) {
    try {
      const next = await voiceState()
      if (id !== generation) return
      state.value = next
      if (active.value) timer = setTimeout(() => poll(id), next.status === 'connecting' ? 450 : 80)
    } catch (error) {
      if (id !== generation) return
      await stop()
      if (!active.value) state.value = { ...idle, status: 'failed', error: String(error) }
    }
  }

  async function start(
    language: Language,
    provider: VoiceProvider = 'codex',
    style: AnswerStyle = 'moderate',
  ) {
    if (busy.value || active.value) return
    const id = ++generation
    state.value = { ...idle, status: 'connecting' }
    try {
      starting = startVoice(language, provider, style)
      await starting
      if (id === generation) await poll(id)
    } catch (error) {
      if (id === generation) state.value = { ...idle, status: 'failed', error: String(error) }
    } finally {
      starting = undefined
    }
  }
  async function approveWorkspace() {
    const request = state.value.trustRequest
    if (!request || busy.value) return
    busy.value = true
    try {
      await confirmWorkspace(request)
      state.value = { ...state.value, trustRequest: undefined }
    } catch (error) {
      await stop()
      state.value = { ...idle, status: 'failed', error: String(error) }
    } finally {
      busy.value = false
    }
  }

  async function toggleMute() {
    const id = ++generation
    clearTimeout(timer)
    busy.value = true
    try {
      await muteVoice(!state.value.muted)
      if (id === generation) await poll(id)
    } catch (error) {
      if (id !== generation) return
      await stop()
      if (!active.value) state.value = { ...idle, status: 'failed', error: String(error) }
    } finally {
      if (id === generation) busy.value = false
    }
  }
  onUnmounted(() => void stop())
  return { state, active, busy, start, stop, toggleMute, approveWorkspace }
}
