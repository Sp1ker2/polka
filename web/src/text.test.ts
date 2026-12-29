import { expect, test } from 'vitest'
import { cloths, fit, plural, quotation, readingTime, spine } from './text'

test('words agree with numbers', () => {
  expect([1, 2, 5, 11, 12, 21, 104, 114].map((n) => plural(n, 'раз', 'раза', 'раз'))).toEqual(['раз', 'раза', 'раз', 'раз', 'раз', 'раз', 'раза', 'раз'])
  expect([10, 180 * 45, 180 * 62, 180 * 60 * 23].map(readingTime)).toEqual(['1 минута', '45 минут', '1 час', '23 часа'])
})

test('a longer book is thicker, and a spine is always the same', () => {
  const book = (words: number) => spine({ id: 'a', words, title: 'Нос', author: 'Николай Гоголь' })
  expect(book(200_000).width).toBeGreaterThan(book(20_000).width)
  expect(book(5)).toEqual(book(5))
})

test('titles fit into the spines', () => {
  expect(fit('Нос', 40, 120)).toBe(15)
  expect(fit('Преступление и наказание', 70, 110)).toBeGreaterThan(12)
  expect(fit('Преступление и наказание', 14, 110)).toBe(0)
})

test('white letters are readable on every spine', () => {
  for (const c of cloths) {
    const [r, g, b] = [1, 3, 5].map((i) => parseInt(c.slice(i, i + 2), 16) / 255).map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4)) as [number, number, number]
    expect(1.05 / (0.2126 * r + 0.7152 * g + 0.0722 * b + 0.05), c).toBeGreaterThan(4.5)
  }
})

test('a quotation has its author, and quotes inside quotes', () => {
  const book = { title: 'Анна Каренина', author: 'Лев Толстой' }
  expect(quotation(' Все смешалось  в доме. ', book, 'Часть первая, I')).toBe('«Все смешалось в доме.»\nЛев Толстой, «Анна Каренина», Часть первая, I')
  expect(quotation('Сказал: «да»\n\n и ушёл', book)).toBe('«Сказал: „да“\nи ушёл»\nЛев Толстой, «Анна Каренина»')
})
