import type { DragSample, OverlayBox } from '../utils/overlay.ts'
type Bridge = { Execute<T>(method: string, args: unknown[]): Promise<T> }
const host = globalThis as typeof globalThis & {
  go?: {
    functions?: { FunctionInterface: Bridge }
    desktop?: {
      Melina: Bridge & {
        TraceDrag?(samples: DragSample[]): Promise<void>
        Overlay?(
          x: number,
          y: number,
          width: number,
          height: number,
          pinned: boolean,
        ): Promise<boolean>
      }
    }
  }
  runtime?: {
    WindowSetAlwaysOnTop(value: boolean): void
    Quit(): void
    BrowserOpenURL(url: string): void
    ClipboardSetText(text: string): Promise<boolean>
  }
}
export const assistantWindow = !!host.go?.desktop?.Melina
export const updateOverlay = ({ x, y, width, height }: OverlayBox, pinned: boolean) =>
  host.go?.desktop?.Melina?.Overlay?.(x, y, width, height, pinned) ?? false
export const pinWindow = (value: boolean) => host.runtime?.WindowSetAlwaysOnTop(value)
export const openPage = (url: string) => host.runtime?.BrowserOpenURL(url)
export const copyText = (text: string) =>
  host.runtime?.ClipboardSetText(text).catch(() => false) ?? Promise.resolve(false)
export const closeAssistant = () => host.runtime?.Quit()
export function execute<T>(method: string, args: unknown[]): Promise<T> {
  const bridge = host.go?.desktop?.Melina ?? host.go?.functions?.FunctionInterface
  if (!bridge) return Promise.reject(new Error('Wails'))
  return bridge.Execute<T>(method, args)
}

const listeners = new Set<() => void>()
let detach: (() => void) | undefined

export function onSaveUpdated(listener: () => void) {
  type Runtime = { EventsOn(event: string, callback: () => void): () => void }
  const host = globalThis as typeof globalThis & { runtime?: Runtime }
  const notify = () => listener()
  listeners.add(notify)
  detach ??= host.runtime?.EventsOn('save.updated', async () => {
    await Promise.allSettled([...listeners].map(async (callback) => await callback()))
  })
  return () => {
    if (listeners.delete(notify) && !listeners.size) {
      detach?.()
      detach = undefined
    }
  }
}

export const traceDrag = (samples: DragSample[]) =>
  host.go?.desktop?.Melina?.TraceDrag?.(samples)?.catch(() =>
    console.warn('Drag trace unavailable')
  )
