import type { Marker } from '../types/atlas.ts'
import { type Ref, ref } from 'vue'
import { tooltipPosition } from '../utils/mapViewport.ts'

export function useMarkerTooltip(viewport: Ref<HTMLElement | undefined>) {
  const tooltip = ref<{ marker: Marker; position: ReturnType<typeof tooltipPosition> }>()
  function hideTooltip() {
    tooltip.value = undefined
  }
  function showTooltip(event: Event, marker: Marker) {
    const canvas = viewport.value?.getBoundingClientRect()
    if (!canvas || !(event.currentTarget instanceof HTMLElement)) return
    const pin = event.currentTarget.getBoundingClientRect()
    tooltip.value = {
      marker,
      position: tooltipPosition(
        pin.x + pin.width / 2 - canvas.x,
        pin.y + pin.height / 2 - canvas.y,
        canvas.width,
        canvas.height,
      ),
    }
  }
  return { tooltip, showTooltip, hideTooltip }
}
