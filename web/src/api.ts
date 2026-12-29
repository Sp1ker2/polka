import { ref } from 'vue'

export interface Book { id: string; title: string; author: string; year: number; kind: string; source: string; words: number; chapters: string[] }
export interface Stats { books: number; passages: number; words: number; forms: number; bytes: number }
export interface QueryWord { text: string; kind: 'exact' | 'typo' | 'prefix' | 'unknown' | 'without'; as?: string }
export interface Reason { word: string; found: string; kind: 'exact' | 'form' | 'typo' | 'prefix' | 'none'; value: number }
export interface Found { book: number; chapter: number; paragraph: number; across?: boolean; score: number; parts: { t: string; hit?: boolean }[]; reasons: Reason[] }
export interface Answer { query: string; words: QueryWord[]; results: Found[]; books: number[]; more: boolean; micros: number }
export interface Chapter { title: string; paragraphs: string[] }
export interface Facts { people: { name: string; chapters: number[] }[]; words: string[]; similar: string[] }
export interface Used { word: string; forms: { text: string; count: number }[]; books: { book: number; count: number }[]; total: number }

export class Refused extends Error {}

export async function get<T>(path: string, params: Record<string, string> = {}, signal?: AbortSignal): Promise<T> {
  const query = new URLSearchParams(Object.entries(params).filter(([, v]) => v)).toString()
  let response: Response
  try {
    response = await fetch(`/api/${path}${query && `?${query}`}`, { signal })
  } catch (e) {
    if (signal?.aborted) throw e
    throw new Refused('Немає зв’язку з бібліотекою. Перевірте інтернет і спробуйте ще раз.')
  }
  const body = await response.json().catch(() => null)
  if (!response.ok || body === null) throw new Refused(body?.error ?? 'Бібліотека не відповіла. Спробуйте ще раз.')
  return body as T
}

export const books = ref<Book[]>([])
export const stats = ref<Stats | null>(null)
export const problem = ref('')
export async function loadBooks() {
  problem.value = ''
  try {
    const all = await get<{ books: Book[]; stats: Stats }>('books')
    books.value = all.books
    stats.value = all.stats
  } catch (e) {
    problem.value = (e as Error).message
  }
}
