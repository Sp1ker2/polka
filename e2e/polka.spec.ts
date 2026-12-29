import { expect, test } from '@playwright/test'

test('a phrase remembered badly finds the book and opens the right place', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('searchbox').fill('еней був парубак маторний')
  const first = page.getByRole('article').first()
  await expect(first).toContainText('Енеїда')
  await expect(page.getByRole('status')).toContainText('«моторний» замість «маторний»')
  await first.getByText('Чому знайшлося').click()
  await expect(first.getByRole('row', { name: /маторний/ })).toContainText('схоже')
  await first.getByRole('link', { name: 'Енеїда' }).click()
  await expect(page).toHaveURL(/\/read\/eneida\/0/)
  await expect(page.locator('.marked')).toContainText('Еней був парубок моторний')
  await expect(page.locator('.marked')).toBeInViewport()
  await page.goBack()
  await expect(page.getByRole('searchbox')).toHaveValue('еней був парубак маторний')
  await expect(page.getByRole('article').first()).toContainText('Енеїда')
})

test('a phrase that begins in one paragraph and ends in the next', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('searchbox').fill('"пятами з Трої накивав він швидко поробивши човни"')
  const first = page.getByRole('article').first()
  await expect(first).toContainText('На стику двох абзаців')
  await first.getByRole('link', { name: 'Енеїда' }).click()
  await expect(page.locator('.marked')).toHaveCount(2)
  await expect(page.locator('.marked').first()).toContainText('накивав')
  await expect(page.locator('.marked').last()).toContainText('човни')
  await expect(page.locator('.marked').first()).toBeInViewport()
})

test('the wrong keyboard is understood, and the settings change the search', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('searchbox').fill('htdt nf cnjuyt lysgh ibhjrbq')
  await expect(page.getByRole('status')).toContainText('реве та стогне дніпр широкий')
  await expect(page.getByRole('article').first()).toContainText('Тарас Шевченко')
  await page.getByRole('searchbox').fill('щщщщщщ')
  await expect(page.getByText('Нічого схожого')).toBeVisible()
  await page.getByRole('searchbox').fill('кайдаж сидів у повітці')
  await expect(page.getByRole('status')).toContainText('«кайдаш»')
  await page.getByText('Як шукати').click()
  await page.getByLabel('пробачати помилки').uncheck()
  await expect(page.getByRole('status')).toContainText('Таких слів у книгах немає: кайдаж')
})

test('the shelf opens a book, and reading goes on from the same place', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('link', { name: 'Кайдашева сім’я', exact: false }).first().click()
  await expect(page.getByRole('heading', { level: 1, name: 'Кайдашева сім’я' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Хто де з’являється' })).toBeVisible()
  await page.getByRole('link', { name: 'Читати', exact: true }).click()
  await expect(page.getByText('Вся Канівщина од самого берега')).toBeVisible()
  await page.locator('[data-p="30"]').evaluate((e) => e.scrollIntoView())
  await expect.poll(() => page.evaluate(() => localStorage.getItem('polka-at-kaidash'))).toMatch(/^0:(29|3\d)$/)
  await page.locator('.bar a').click()
  await page.getByRole('link', { name: 'Читати далі' }).click()
  await expect(page.locator('.marked')).toBeInViewport()
})

test('a selected piece is copied with its author and a link to the place', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  await page.goto('/read/eneida/0')
  const take = page.getByRole('button', { name: 'Скопіювати цитату' })
  await expect(page.locator('[data-p]').first()).toBeVisible()
  await expect(take).toHaveCount(0)
  const n = await page.evaluate(() => {
    const p = [...document.querySelectorAll<HTMLElement>('[data-p]')].find((x) => x.textContent!.startsWith('Еней був парубок'))!
    getSelection()!.setBaseAndExtent(p.firstChild!, 0, p.firstChild!, 25)
    return p.dataset.p
  })
  await take.click()
  await expect(page.getByRole('button', { name: 'Скопійовано' })).toBeVisible()
  const text = await page.evaluate(() => navigator.clipboard.readText())
  expect(text).toMatch(/^«Еней був парубок моторний.*»\nІван Котляревський, «Енеїда»/)
  await page.goto(text.split('\n').at(-1)!)
  await expect(page.locator('.marked')).toHaveAttribute('data-p', n!)
})

test('a word shows where it is used', async ({ page }) => {
  await page.goto('/word/парубком')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('парубок')
  await expect(page.getByRole('row').first()).toBeVisible()
  await page.goto('/word/смартфон')
  await expect(page.getByText('Такого слова в книгах немає')).toBeVisible()
})

test('the game counts right answers', async ({ page }) => {
  const answer = page.waitForResponse('**/api/quote')
  await page.goto('/guess')
  const { book } = await (await answer).json()
  const { books } = await (await page.request.get('/api/books')).json()
  await page.locator('li button', { hasText: `${books[book].title}${books[book].author}` }).click()
  await expect(page.getByText('Правильно!')).toBeVisible()
  await expect(page.getByText('Вгадано поспіль: 1')).toBeVisible()
})

test('phone: nothing sticks out; the lamp turns the night on and it stays', async ({ browser }) => {
  const page = await (await browser.newContext({ viewport: { width: 360, height: 740 }, colorScheme: 'light' })).newPage()
  for (const path of ['/', '/?q=козак', '/book/eneida', '/read/kobzar/1', '/word/козак', '/guess']) {
    await page.goto(path)
    await expect(page.getByRole('heading').first()).toBeVisible()
    expect(await page.evaluate(() => document.documentElement.scrollWidth), path).toBeLessThanOrEqual(360)
  }
  await page.getByRole('button', { name: 'Увімкнути ніч' }).click()
  await page.reload()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
})
