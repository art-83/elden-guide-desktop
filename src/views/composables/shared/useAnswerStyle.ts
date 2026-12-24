import { ref } from 'vue'
import type { AnswerStyle } from '../../types/voice.ts'
import { answerStyle, saveAnswerStyle } from '../../utils/voice.ts'

const style = ref<AnswerStyle>(answerStyle())

// The main window and the Melina window share the saved choice.
globalThis.addEventListener?.('storage', () => style.value = answerStyle())

export function useAnswerStyle() {
  function choose(next: AnswerStyle) {
    style.value = next
    saveAnswerStyle(next)
  }
  const refresh = () => style.value = answerStyle()
  return { style, choose, refresh }
}
