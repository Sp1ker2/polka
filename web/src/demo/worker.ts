// The search engine of the server, built as WebAssembly, lives here. It takes
// its files from the site: everything is packed, so we unpack it on the way.
interface Engine { ask(path: string, query: string): Promise<{ code: number; body: string }>; prepare(): Promise<void> }
declare const self: {
  postMessage(news: News): void
  onmessage: (e: MessageEvent<Order>) => void
  polka: Engine
  polkaFiles: { get(name: string): Promise<Uint8Array>; open(name: string): Promise<ReadableStreamDefaultReader<Uint8Array>>; started(): void; failed(why: string): void }
  Go: new () => { importObject: WebAssembly.Imports; run(instance: WebAssembly.Instance): Promise<void> }
}
export type Order = { id: number; path: string; query: string } | { id: number; prepare: true }
export type News = { kind: 'progress'; loaded: number; total: number } | { kind: 'started' } | { kind: 'failed' } | { kind: 'answer'; id: number; code: number; body: string }

const folder = import.meta.env.BASE_URL + import.meta.env.VITE_ENGINE + '/'
const tell = (news: News) => self.postMessage(news)

let loaded = 0
let total = 0
/** A packed file as a stream. Big ones tell how much is ready. */
async function file(name: string, count: boolean) {
  const response = await fetch(`${folder}${name}.gz`)
  if (!response.ok || !response.body) throw new Error(`${name}: ${response.status}`)
  if (!count) return response.body.pipeThrough(new DecompressionStream('gzip'))
  total += Number(response.headers.get('Content-Length')) || 0
  const counter = new TransformStream<Uint8Array<ArrayBuffer>, Uint8Array<ArrayBuffer>>({
    transform(piece, next) {
      loaded += piece.length
      tell({ kind: 'progress', loaded, total })
      next.enqueue(piece)
    },
  })
  return response.body.pipeThrough(counter).pipeThrough(new DecompressionStream('gzip'))
}

self.polkaFiles = {
  get: async (name) => new Uint8Array(await new Response(await file(name, name === 'catalogue.json')).arrayBuffer()),
  open: async (name) => {
    loaded = total = 0
    return (await file(name, true)).getReader()
  },
  started: () => tell({ kind: 'started' }),
  failed: () => tell({ kind: 'failed' }),
}

self.onmessage = async (event) => {
  if (event.origin !== '') return // the page that has started this thread has none, anybody else has
  const { data } = event
  const { id } = data
  try {
    if ('prepare' in data) {
      await self.polka.prepare()
      tell({ kind: 'answer', id, code: 200, body: '' })
    } else tell({ kind: 'answer', id, ...(await self.polka.ask(data.path, data.query)) })
  } catch {
    tell({ kind: 'answer', id, code: 503, body: '' })
  }
}

async function start() {
  const [code] = await Promise.all([
    file('polka.wasm', true).then((s) => new Response(s, { headers: { 'Content-Type': 'application/wasm' } })),
    import(/* @vite-ignore */ `${folder}wasm_exec.js`),
  ])
  const go = new self.Go()
  const { instance } = await WebAssembly.instantiateStreaming(code, go.importObject)
  await go.run(instance) // until the page is closed
}
start().catch(() => tell({ kind: 'failed' }))
