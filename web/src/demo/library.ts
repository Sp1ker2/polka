import { reactive } from 'vue'
import type { News, Order } from './worker'

/** What the line at the top of the page says. */
export const state = reactive({ stage: 'start' as 'start' | 'shelf' | 'index' | 'ready' | 'broken' | 'failed', loaded: 0, total: 0 })

export interface Port { postMessage(order: Order): void; terminate(): void; onmessage: ((e: MessageEvent<News>) => void) | null; onerror: ((e: ErrorEvent) => void) | null }
type Question = { path: string; query: string } | { prepare: true }
type Reply = { code: number; body: string }

const old = 'Цей браузер застарий для пошуку всередині сторінки. Оновіть його або відкрийте в іншому.'
const lost = 'Не вдалося завантажити бібліотеку. Перевірте інтернет і спробуйте ще раз.'
const text = 'Не вдалося завантажити текст. Перевірте інтернет і спробуйте ще раз.'
const refuse = (error: string): Reply => ({ code: 503, body: JSON.stringify({ error }) })

/** Asks the engine in the worker and starts it again if it could not start. */
export function library(create: () => Port, shelf: () => Promise<string> = async () => '') {
  let worker: Port | undefined
  let started: Promise<boolean> | undefined
  let index: Promise<void> | undefined
  let again: (() => void) | undefined
  let last = 0
  const waiting = new Map<number, (r: Reply) => void>()

  function start() {
    state.stage = 'start'
    state.loaded = state.total = 0
    return new Promise<boolean>((done) => {
      const mine = (worker = create())
      const fail = () => {
        mine.terminate()
        started = index = undefined
        state.stage = 'broken'
        for (const answer of waiting.values()) answer(refuse(lost))
        waiting.clear()
        done(false)
      }
      mine.onerror = fail
      mine.onmessage = ({ data }) => {
        if (data.kind === 'progress') [state.loaded, state.total] = [data.loaded, data.total]
        else if (data.kind === 'started') {
          state.stage = 'shelf'
          done(true)
        } else if (data.kind === 'failed') fail()
        else {
          waiting.get(data.id)?.({ code: data.code, body: data.body })
          waiting.delete(data.id)
        }
      }
    })
  }
  async function send(order: Question): Promise<Reply> {
    if (!(await (started ??= start()))) return refuse(lost)
    return new Promise((answer) => {
      waiting.set(++last, answer)
      worker!.postMessage({ id: last, ...order })
    })
  }

  /** Brings the index. If it fails, waits until the reader presses "again". */
  function prepare() {
    return (index ??= (async () => {
      for (;;) {
        if (!(await (started ??= start()))) return void (index = undefined)
        state.stage = 'index'
        state.loaded = state.total = 0
        if ((await send({ prepare: true })).code === 200) return void (state.stage = 'ready')
        state.stage = 'failed'
        await new Promise<void>((r) => (again = r))
      }
    })())
  }

  let turn: Promise<unknown> = Promise.resolve()
  /** Searches go one by one, and those that nobody waits for are skipped. */
  function search(query: string, signal?: AbortSignal): Promise<Reply> {
    const mine = turn.then(async () => {
      await prepare()
      signal?.throwIfAborted()
      return send({ path: 'search', query })
    })
    turn = mine.catch(() => {})
    return mine
  }

  async function ask(path: string, query: string, signal?: AbortSignal): Promise<Reply> {
    if (typeof DecompressionStream === 'undefined' || typeof WebAssembly === 'undefined') return refuse(old)
    if (path === 'word') await prepare()
    if (path === 'books') {
      void (started ??= start())
      const body = await shelf().catch(() => '') // without it the engine answers
      if (body) return { code: 200, body }
    }
    const reply = await (path === 'search' ? search(query, signal) : send({ path, query }))
    signal?.throwIfAborted()
    return reply.body ? reply : refuse(text)
  }
  return { ask, prepare, retry: () => (state.stage === 'broken' ? void (started ??= start()) : again?.()) }
}
