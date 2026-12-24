import { ref } from 'vue'
export function useFavorites() {
  const stars = ref(
    new Set((localStorage.getItem('favorites') ?? '').split(',').map(Number).filter(Boolean)),
  )
  function favorite(id: number) {
    if (stars.value.has(id)) stars.value.delete(id)
    else stars.value.add(id)
    localStorage.setItem('favorites', [...stars.value].join(','))
  }
  return { stars, favorite }
}
