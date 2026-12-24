<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { hairFrames, loopSeconds } from '../utils/hair'

defineProps<{ src: string }>()
const emit = defineEmits<{ ready: [] }>()
const left = ref<HTMLImageElement>()
const right = ref<HTMLImageElement>()
const reduced = matchMedia('(prefers-reduced-motion: reduce)')
let animations: Animation[] = []
function stop() {
  for (const animation of animations) animation.cancel()
  animations = []
}
function play() {
  stop()
  if (reduced.matches || !left.value || !right.value) return
  const timing = { duration: loopSeconds * 1000, iterations: Infinity }
  animations = [
    left.value.animate(hairFrames('left'), timing),
    right.value.animate(hairFrames('right'), timing),
  ]
}
onMounted(() => {
  reduced.addEventListener('change', play)
  play()
})
onUnmounted(() => {
  reduced.removeEventListener('change', play)
  stop()
})
</script>
<template>
  <div class="hair" aria-hidden="true">
    <img ref="left" @load="emit('ready')" class="left" :src="src" draggable="false" alt="" />
    <img ref="right" class="right" :src="src" draggable="false" alt="" />
  </div>
</template>
<style scoped>
.hair,
.hair img {
  grid-area: 1/1;
  width: 100%;
  min-width: 0;
  aspect-ratio: 1;
  pointer-events: none;
}
.hair {
  display: grid;
}
/* Sample the loose side locks from the same portrait as the fixed face. */
.left {
  transform-origin: 22% 37%;
  mask-image: radial-gradient(ellipse 19% 19% at 10% 51%, #000 87%, transparent);
}
.right {
  transform-origin: 78% 37%;
  mask-image: radial-gradient(ellipse 19% 19% at 90% 51%, #000 87%, transparent);
}
</style>
