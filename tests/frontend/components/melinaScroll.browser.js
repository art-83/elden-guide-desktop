// Run on the Melina page with a transcript longer than the viewport.
async function checkMelinaScroll() {
  const stream = document.querySelector('.chat .stream')
  const last = stream.querySelector('.turn:last-child')
  if (!last || stream.scrollHeight <= stream.clientHeight) {
    throw Error('Expected a scrollable conversation')
  }
  const initial = stream.scrollTop
  try {
    for (const top of [0, stream.scrollHeight, stream.scrollHeight * 2]) {
      stream.scrollTop = top
      await new Promise(resolve => requestAnimationFrame(resolve))
      const root = document.scrollingElement
      if (root.scrollTop || root.scrollHeight > root.clientHeight + 1) {
        throw Error('The transcript extends the outer document')
      }
    }
    const gap = stream.getBoundingClientRect().bottom - last.getBoundingClientRect().bottom
    if (gap < -1 || gap > 80 || getComputedStyle(stream).overscrollBehaviorY !== 'none') {
      throw Error('Scrolling should stop at the last message')
    }
  } finally {
    stream.scrollTop = initial
  }
}
