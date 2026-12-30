import { library } from './library'

const shelf = `${import.meta.env.BASE_URL}${import.meta.env.VITE_ENGINE}/shelf.json.gz`

export const demo = library(() => new Worker(new URL('./worker.ts', import.meta.url), { type: 'module' }), async () => {
  const { ok, body } = await fetch(shelf)
  return ok && body ? new Response(body.pipeThrough(new DecompressionStream('gzip'))).text() : ''
})

/** The pages ask /api/ as always, but the answers come from the worker. */
export function start() {
  const network = window.fetch.bind(window)
  window.fetch = async (input, init) => {
    const url = new URL(input instanceof Request ? input.url : input, location.origin)
    if (url.origin !== location.origin || !url.pathname.startsWith('/api/')) return network(input, init)
    const { code, body } = await demo.ask(url.pathname.slice(5), url.search.slice(1), init?.signal ?? undefined)
    return new Response(body, { status: code, headers: { 'Content-Type': 'application/json' } })
  }
  // Other sites do not open inside a frame.
  if (window.top !== window) {
    addEventListener('click', (e) => {
      const link = (e.target as Element).closest?.('a')
      if (link && link.origin !== location.origin && !link.target) link.target = '_blank'
    }, true)
  }
}
