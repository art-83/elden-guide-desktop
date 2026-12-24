export type VoiceProvider = 'codex' | 'antigravity'
export type AnswerStyle = 'moderate' | 'descriptive'

export interface VoiceState {
  status: 'idle' | 'connecting' | 'connected' | 'failed'
  speaking: boolean
  inputLevel: number
  outputLevel: number
  muted: boolean
  trustRequest?: string
  error?: string
}

export interface Conversation {
  id: string
  title: string
  count: number
  updated: string
}

export interface TranscriptLine {
  text: string
  role: 'assistant' | 'user'
  provider: VoiceProvider
  callId: string
  started: string
}
