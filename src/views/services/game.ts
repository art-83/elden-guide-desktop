import { execute } from './bridge.ts'
import type { GameLaunch } from '../types/game.ts'

export const launchGame = () => execute<GameLaunch>('game.launch', [])
export const chooseGameDirectory = () => execute<GameLaunch>('game.choose_directory', [])
export const fetchGameState = () => execute<GameLaunch>('game.state', [])
export const stopGame = () => execute<GameLaunch>('game.stop', [])
