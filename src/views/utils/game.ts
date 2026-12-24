import type { GameLaunch } from '../types/game.ts'
import type { Language } from '../types/wiki.ts'

export const gamePollDelay = ({ status }: GameLaunch) =>
  status === 'starting' || status === 'stopping' ? 250 : 500

export const needsDirectory = (state: GameLaunch) => state.status === 'needs_directory'
export const canLaunch = (state: GameLaunch) => state.status === 'idle' || state.status === 'failed'
export const canStop = (state: GameLaunch) => state.status === 'running' && state.modLoaded

export function launchLabel(state: GameLaunch, language: Language) {
  const t = (pt: string, en: string) => (language === 'pt' ? pt : en)
  switch (state.status) {
    case 'needs_directory':
      return t('Selecionar pasta do jogo', 'Select game folder')
    case 'starting':
      return t('Abrindo…', 'Starting…')
    case 'stopping':
      return t('Parando…', 'Stopping…')
    case 'running':
    case 'external':
      return t('Jogo rodando', 'Game running')
    case 'failed':
      return t('Tentar de novo', 'Try again')
    default:
      return t('Jogar Elden Ring', 'Play Elden Ring')
  }
}
