import { execute } from './bridge.ts'
import type { Language } from '../types/wiki.ts'
import type { AnswerStyle, VoiceProvider, VoiceState } from '../types/voice.ts'

export const startVoice = (
  language: Language,
  provider: VoiceProvider = 'codex',
  style: AnswerStyle = 'moderate',
) => execute<void>('voice.start', [language, provider, style])
export const confirmWorkspace = (request: string) =>
  execute<void>('voice.confirmWorkspace', [request])
export const muteVoice = (muted: boolean) => execute<void>('voice.mute', [muted])
export const stopVoice = () => execute<void>('voice.stop', [])
export const voiceState = () => execute<VoiceState>('voice.state', ['activity'])
export const openVoice = () => execute<void>('voice.open', [])

export const liveTranscript = () =>
  execute<{
    status: VoiceState['status']
    provider: VoiceProvider
    conversation: string
    messages: { role: 'user' | 'assistant'; text: string }[] | null
  }>('voice.state', ['transcript'])
export const sendVoiceText = (text: string) => execute<void>('voice.send', [text])

export type ExplorationMode = 'silent' | 'discreet' | 'assisted'
export interface Exploration {
  mode: ExplorationMode
  slot: number | null
  characters?: { slot: number; name: string; level: number }[]
  suggestion?: { title: string; translation: string; direction: string; category: string }
}
export const exploration = (...args: unknown[]) => execute<Exploration>('world.exploration', args)
