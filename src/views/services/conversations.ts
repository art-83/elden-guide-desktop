import { execute } from './bridge.ts'
import type { Conversation, TranscriptLine } from '../types/voice.ts'

export const conversations = {
  list: () => execute<Conversation[]>('conversations.list', []),
  read: (id: string) => execute<TranscriptLine[]>('conversations.read', [id]),
  rename: (id: string, title: string) => execute<void>('conversations.rename', [id, title]),
  remove: (id: string) => execute<void>('conversations.delete', [id]),
}
