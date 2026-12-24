import { onMounted, onUnmounted, ref } from 'vue'
import { chooseGameDirectory, fetchGameState, launchGame, stopGame } from '../services/game.ts'
import type { GameLaunch } from '../types/game.ts'
import { canLaunch, canStop, gamePollDelay } from '../utils/game.ts'

export function useGameLauncher() {
  const state = ref<GameLaunch>({ status: 'unavailable', modLoaded: false })
  const invalidDirectory = ref(false)
  const stopFailed = ref(false)
  let timer: ReturnType<typeof setTimeout> | undefined
  let generation = 0

  async function update(action: () => Promise<GameLaunch> = fetchGameState) {
    clearTimeout(timer)
    const id = ++generation
    const previous = state.value
    if (action === stopGame || action === launchGame) {
      stopFailed.value = false
      state.value = { status: action === stopGame ? 'stopping' : 'starting', modLoaded: false }
    }
    try {
      const next = await action()
      if (id !== generation) return
      if (previous.status === 'stopping' && next.status === 'running') stopFailed.value = true
      state.value = next
      if (action === chooseGameDirectory) invalidDirectory.value = false
    } catch {
      if (id !== generation) return
      if (action === chooseGameDirectory) invalidDirectory.value = true
      if (action === stopGame) stopFailed.value = true
      state.value = action === fetchGameState
        ? { status: 'unavailable', modLoaded: false }
        : previous
    }
    if (id === generation) timer = setTimeout(() => update(), gamePollDelay(state.value))
  }
  function toggle() {
    if (canStop(state.value)) return update(stopGame)
    if (canLaunch(state.value)) return update(launchGame)
  }
  onMounted(() => update())
  onUnmounted(() => {
    ++generation
    clearTimeout(timer)
  })
  return {
    state,
    invalidDirectory,
    stopFailed,
    toggle,
    chooseDirectory: () => update(chooseGameDirectory),
  }
}
