import type { AnswerStyle, VoiceState } from '../types/voice.ts'

export function portrait(state: VoiceState) {
  if (state.status !== 'connected') return 'idle'
  if (state.speaking) return 'speaking'
  return state.muted ? 'idle' : 'listening'
}

export function meterPercent(level: number) {
  return Number.isFinite(level) ? Math.round(Math.max(0, Math.min(1, level)) * 100) : 0
}

// Drive the two original cels from incoming audio polls, without an idle timer.
export function speechMouth() {
  let open = false
  let peak = 0
  let changed = 0
  return (state: VoiceState, now: number) => {
    const level = meterPercent(state.outputLevel)
    if (portrait(state) !== 'speaking' || level < 15) {
      open = false
      peak = 0
      return false
    }
    const elapsed = now - changed
    if (!open) {
      if (peak && elapsed < 70) return false
      peak = level
      changed = now
      open = true
    } else {
      peak = Math.max(peak, level)
      // Follow syllable dips first. Briefly close on sustained, even output.
      if (elapsed >= 120 && (peak - level >= 12 || elapsed >= 160 + peak * 1.5)) {
        open = false
        changed = now
      }
    }
    return open
  }
}

export const answerStyle = (storage: Pick<Storage, 'getItem'> = localStorage): AnswerStyle =>
  storage.getItem('answer-style') === 'descriptive' ? 'descriptive' : 'moderate'

export const saveAnswerStyle = (
  style: AnswerStyle,
  storage: Pick<Storage, 'setItem'> = localStorage,
) => storage.setItem('answer-style', style)
