export const hairFPS = 24
export const loopSeconds = 8

// Two hanging locks share the same breeze. Their lengths and response times differ.
export function hairFrames(side: 'left' | 'right') {
  const count = loopSeconds * hairFPS
  const delay = side === 'left' ? 0 : 0.19
  const amplitude = side === 'left' ? 1.65 : 1.4
  return Array.from({ length: count + 1 }, (_, index) => {
    const phase = 2 * Math.PI * ((index % count) / hairFPS - delay) / loopSeconds
    const swing = amplitude *
      (0.68 * Math.sin(2 * phase) + 0.31 * Math.sin(3 * phase + 0.5) + 0.14 * Math.sin(5 * phase))
    return {
      offset: index / count,
      transform: 'rotate(' + swing.toFixed(4) + 'deg)',
      easing: 'steps(1, end)',
    }
  })
}
