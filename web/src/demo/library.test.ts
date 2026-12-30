import { beforeEach, expect, test, vi } from 'vitest'
import { library, state, type Port } from './library'
import type { News, Order } from './worker'

vi.stubGlobal('DecompressionStream', class {})

/** A worker that starts at once and answers when it is told to. */
class Fake implements Port {
  static all: Fake[] = []
  static starts = true
  onmessage: Port['onmessage'] = null
  onerror: Port['onerror'] = null
  orders: Order[] = []
  dead = false
  constructor() {
    Fake.all.push(this)
    setTimeout(() => this.say({ kind: Fake.starts ? 'started' : 'failed' }))
  }
  say(data: News) { this.onmessage?.({ data } as MessageEvent<News>) }
  postMessage(order: Order) { this.orders.push(order) }
  terminate() { this.dead = true }
  answer(code = 200, body = '{}') { this.say({ kind: 'answer', id: this.orders.at(-1)!.id, code, body }) }
}
const soon = () => new Promise((r) => setTimeout(r, 5))
beforeEach(() => {
  Fake.all = []
  Fake.starts = true
})

test('books do not wait for the index, a search does', async () => {
  const demo = library(() => new Fake())
  const books = demo.ask('books', '')
  await soon()
  expect(Fake.all[0]!.orders).toEqual([{ id: 1, path: 'books', query: '' }])
  Fake.all[0]!.answer(200, '[]')
  expect(await books).toEqual({ code: 200, body: '[]' })
  const found = demo.ask('search', 'q=a')
  await soon()
  expect(state.stage).toBe('index')
  expect(Fake.all[0]!.orders.at(-1)).toEqual({ id: 2, prepare: true })
  Fake.all[0]!.answer(200, '')
  await soon()
  expect(state.stage).toBe('ready')
  Fake.all[0]!.answer(200, '{"results":[]}')
  expect((await found).code).toBe(200)
  expect(Fake.all).toHaveLength(1)
})

test('a ready list of books does not wait for the engine', async () => {
  const demo = library(() => new Fake(), async () => '{"books":[]}')
  expect(await demo.ask('books', '')).toEqual({ code: 200, body: '{"books":[]}' })
  expect(Fake.all).toHaveLength(1) // it is already on the way
  const lost = library(() => new Fake(), () => Promise.reject(new Error('no file')))
  const books = lost.ask('books', '')
  await soon()
  Fake.all[1]!.answer(200, '[]')
  expect((await books).body).toBe('[]')
})

test('an engine that has not come can be asked for again', async () => {
  Fake.starts = false
  const demo = library(() => new Fake(), async () => '{}')
  await demo.ask('books', '')
  await soon()
  expect(state.stage).toBe('broken')
  Fake.starts = true
  demo.retry()
  await soon()
  expect(state.stage).toBe('shelf')
})

test('searches nobody waits for are skipped', async () => {
  const demo = library(() => new Fake())
  const stop = new AbortController()
  const first = demo.ask('search', 'q=a')
  const second = demo.ask('search', 'q=ab', stop.signal)
  const third = demo.ask('search', 'q=abc')
  await soon()
  stop.abort()
  Fake.all[0]!.answer(200, '')
  await soon()
  Fake.all[0]!.answer()
  await first
  await expect(second).rejects.toThrow()
  await soon()
  expect(Fake.all[0]!.orders.map((o) => ('query' in o ? o.query : ''))).toEqual(['', 'q=a', 'q=abc'])
  Fake.all[0]!.answer()
  await third
})

test('after a failure the reader can try again', async () => {
  Fake.starts = false
  const demo = library(() => new Fake())
  expect(await demo.ask('books', '')).toMatchObject({ code: 503, body: expect.stringContaining('Не вдалося завантажити бібліотеку') })
  expect(Fake.all[0]!.dead).toBe(true)
  Fake.starts = true
  const found = demo.ask('search', 'q=a')
  await soon()
  Fake.all[1]!.answer(503, '')
  await soon()
  expect(state.stage).toBe('failed')
  demo.retry()
  await soon()
  Fake.all[1]!.answer(200, '')
  await soon()
  Fake.all[1]!.answer()
  expect((await found).code).toBe(200)
})
