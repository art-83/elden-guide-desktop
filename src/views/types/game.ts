export type LaunchStatus =
  | 'unavailable'
  | 'needs_directory'
  | 'idle'
  | 'starting'
  | 'stopping'
  | 'running'
  | 'external'
  | 'failed'
export type GameLaunch = { status: LaunchStatus; modLoaded: boolean }
