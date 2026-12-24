/**
 * Shares one request per key, including while it is pending. Failed requests
 * and missing values are dropped so the next caller tries again.
 */
export function requestCache<T>() {
  const requests = new Map<string | number, Promise<T>>()
  return (key: string | number, load: () => Promise<T>) => {
    const cached = requests.get(key)
    if (cached) return cached
    const request = load()
    requests.set(key, request)
    request.then(
      (value) => value === undefined && requests.delete(key),
      () => requests.delete(key),
    )
    return request
  }
}
