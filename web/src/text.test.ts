import { expect, test } from 'vitest'
import { cloths, fit, plural, quotation, readingTime, spine } from './text'

test('words agree with numbers', () => {
  expect([1, 2, 5, 11, 12, 21, 104, 114].map((n) => plural(n, 'раз', 'рази', 'разів'))).toEqual(['раз', 'рази', 'разів', 'разів', 'разів', 'раз', 'рази', 'разів'])
  expect([10, 180 * 45, 180 * 62, 180 * 60 * 23].map(readingTime)).toEqual(['1 хвилина', '45 хвилин', '1 година', '23 години'])
})

test('a longer book is thicker, and a spine is always the same', () => {
  const book = (words: number) => spine({ id: 'a', words, title: 'Хо', author: 'Михайло Коцюбинський' })
  expect(book(200_000).width).toBeGreaterThan(book(20_000).width)
  expect(book(5)).toEqual(book(5))
})

test('titles fit into the spines', () => {
  expect(fit('Хо', 40, 120)).toBe(15)
  expect(fit('Тіні забутих предків', 70, 110)).toBeGreaterThan(12)
  expect(fit('Тіні забутих предків', 14, 110)).toBe(0)
})

test('white letters are readable on every spine', () => {
  for (const c of cloths) {
    const [r, g, b] = [1, 3, 5].map((i) => parseInt(c.slice(i, i + 2), 16) / 255).map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4)) as [number, number, number]
    expect(1.05 / (0.2126 * r + 0.7152 * g + 0.0722 * b + 0.05), c).toBeGreaterThan(4.5)
  }
})

test('a quotation has its author, and quotes inside quotes', () => {
  const book = { title: 'Лісова пісня', author: 'Леся Українка' }
  expect(quotation(' Ні! Я жива!  Я буду вічно жити! ', book, 'Дія третя')).toBe('«Ні! Я жива! Я буду вічно жити!»\nЛеся Українка, «Лісова пісня», Дія третя')
  expect(quotation('Сказав: «так»\n\n і пішов', book)).toBe('«Сказав: „так“\nі пішов»\nЛеся Українка, «Лісова пісня»')
})
