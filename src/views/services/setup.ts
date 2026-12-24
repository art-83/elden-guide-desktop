import { execute } from './bridge.ts'
import type { Assistant, AssistantCheck, SetupProgress, SetupState } from '../types/setup.ts'

export const fetchSetup = () => execute<SetupState>('setup.state', [])
export const checkAssistant = (name: Assistant) =>
  execute<AssistantCheck>('setup.check_assistant', [name])
export const installLauncher = () => execute<void>('setup.install_launcher', [])
export const fetchSetupProgress = () => execute<SetupProgress>('setup.progress', [])
export const cancelSetup = () => execute<void>('setup.cancel', [])
