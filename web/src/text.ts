export function plural(n: number, one: string, few: string, many: string): string {
  const [d, h] = [n % 10, n % 100]
  if (d === 1 && h !== 11) return one
  return d >= 2 && d <= 4 && (h < 12 || h > 14) ? few : many
}
export const number = (n: number) => new Intl.NumberFormat('uk').format(n)

/** Reading aloud in the head: about 180 words a minute. */
export function readingTime(words: number): string {
  const minutes = Math.max(1, Math.round(words / 180))
  if (minutes < 60) return `${minutes} ${plural(minutes, 'хвилина', 'хвилини', 'хвилин')}`
  const hours = Math.round(minutes / 60)
  return `${hours} ${plural(hours, 'година', 'години', 'годин')}`
}

/** Colours of the spines: one for an author, white letters are readable on each. */
export const cloths = ['#8c2f39', '#1f5673', '#7a4b12', '#3c5a2a', '#5b3a78', '#a23f1d', '#20605a', '#3d4270', '#87375f', '#4f4a3c', '#1b6a3e', '#6d2f1f']

export function hash(s: string): number {
  let h = 2166136261
  for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619)
  return h >>> 0
}

const smooth = (n: number, from: number, to: number) => Math.min(to, Math.max(from, n))
/** A long novel is a thick book. */
export function spine(book: { id: string; words: number; title: string; author: string }) {
  const h = hash(book.id)
  const size = { width: Math.round(smooth(24 + Math.sqrt(book.words) / 9, 30, 78)), height: 134 + (h % 5) * 9, bands: h % 4 }
  const surname = book.author.split(' ').at(-1)!
  // The author stands there only if the title stays readable.
  const both = fit(book.title, size.width, size.height - 34 - surname.length * 7)
  return both >= 12.5 ? { ...size, font: both, surname } : { ...size, font: fit(book.title, size.width, size.height - 26), surname: '' }
}

/** The largest letters that let a title fit into a spine, 0 if none do. */
export function fit(title: string, width: number, length: number): number {
  for (let font = 15; font >= 9; font -= 0.5) {
    const room = length / (font * 0.62)
    let lines = 1
    let used = 0
    for (const word of title.split(' ')) {
      if (word.length > room) lines = 99
      if (used && used + 1 + word.length > room) {
        lines++
        used = 0
      }
      used += (used ? 1 : 0) + word.length
    }
    if (lines * font * 1.1 <= width - 5) return font
  }
  return 0
}

/** A quotation as it is written in Ukrainian texts: quotes inside quotes are of the other kind. */
export function quotation(text: string, book: { title: string; author: string }, chapter = ''): string {
  const plain = text.trim().replace(/[ \t]+/g, ' ').replace(/ *\n+ */g, '\n')
  const inside = plain.replace(/«/g, '„').replace(/»/g, '“')
  return `«${inside}»\n${book.author}, «${book.title.replace(/«/g, '„').replace(/»/g, '“')}»${chapter && `, ${chapter}`}`
}
