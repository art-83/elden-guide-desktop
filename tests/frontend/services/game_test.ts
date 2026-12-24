import {
  chooseGameDirectory,
  fetchGameState,
  launchGame,
  stopGame,
} from '../../../src/views/services/game.ts'
import {
  canLaunch,
  canStop,
  gamePollDelay,
  launchLabel,
} from '../../../src/views/utils/game.ts'
import type { GameLaunch, LaunchStatus } from '../../../src/views/types/game.ts'

const state = (status: LaunchStatus, modLoaded = false): GameLaunch => ({
  status,
  modLoaded,
})

Deno.test('the game can only be launched while closed', () => {
  const allowed = ([
    'unavailable',
    'needs_directory',
    'idle',
    'starting',
    'stopping',
    'running',
    'external',
    'failed',
  ] as const)
    .filter((status) => canLaunch(state(status)))
  if (allowed.join() !== 'idle,failed') throw Error(allowed.join())
})
Deno.test('running labels keep the same wording', () => {
  if (
    launchLabel(state('idle'), 'pt') !== 'Jogar Elden Ring' ||
    launchLabel(state('running', true), 'pt') !== 'Jogo rodando' ||
    launchLabel(state('running'), 'en') !== 'Game running'
  ) throw Error('Invalid label')
})
Deno.test('launcher services call Wails without arguments', async () => {
  const host = globalThis as typeof globalThis & { go?: unknown }
  const calls: unknown[] = []
  try {
    host.go = {
      functions: {
        FunctionInterface: {
          Execute(...args: unknown[]) {
            calls.push(args)
            return Promise.resolve(state('idle'))
          },
        },
      },
    }
    await launchGame()
    await stopGame()
    await fetchGameState()
    await chooseGameDirectory()
    if (
      JSON.stringify(calls) !==
        '[["game.launch",[]],["game.stop",[]],["game.state",[]],["game.choose_directory",[]]]'
    ) {
      throw Error(JSON.stringify(calls))
    }
  } finally {
    delete host.go
  }
})
Deno.test('Stop is available only to a running session with the library loaded', () => {
  if (
    !canStop(state('running', true)) || canStop(state('running')) ||
    canStop(state('external', true)) || canStop(state('stopping', true))
  ) throw Error('Unexpected stop availability')
  if (launchLabel(state('stopping'), 'pt') !== 'Parando…') {
    throw Error('Missing stop feedback')
  }
})
Deno.test('launcher checks game transitions more often than stable process states',()=>{
 for(const status of ['starting','stopping'] as const){
   if(gamePollDelay(state(status))!==250)throw Error(status)
 }
 for(const status of ['running','external','idle','failed','unavailable','needs_directory'] as const){
   if(gamePollDelay(state(status))!==500)throw Error(status)
 }
})
