import { expect, test } from '@playwright/test'

test('a phrase remembered badly finds the book and opens the right place', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('searchbox').fill('все счасливые семьи похожы')
  const first = page.getByRole('article').first()
  await expect(first).toContainText('Анна Каренина')
  await expect(page.getByRole('status')).toContainText('«счастливые» вместо «счасливые»')
  await first.getByText('Почему нашлось').click()
  await expect(first.getByRole('row', { name: /счасливые/ })).toContainText('похоже')
  await first.getByRole('link', { name: 'Анна Каренина' }).click()
  await expect(page).toHaveURL(/\/read\/karenina\/0/)
  await expect(page.locator('.marked')).toContainText('Все счастливые семьи похожи друг на друга')
  await expect(page.locator('.marked')).toBeInViewport()
  await page.goBack()
  await expect(page.getByRole('searchbox')).toHaveValue('все счасливые семьи похожы')
  await expect(page.getByRole('article').first()).toContainText('Анна Каренина')
})

test('a phrase that begins in one paragraph and ends in the next', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('searchbox').fill('"несчастлива по-своему все смешалось в доме Облонских"')
  const first = page.getByRole('article').first()
  await expect(first).toContainText('На стыке двух абзацев')
  await first.getByRole('link', { name: 'Анна Каренина' }).click()
  await expect(page.locator('.marked')).toHaveCount(2)
  await expect(page.locator('.marked').first()).toContainText('Все счастливые семьи')
  await expect(page.locator('.marked').last()).toContainText('Облонских')
  await expect(page.locator('.marked').first()).toBeInViewport()
})

test('the wrong keyboard is understood, and the settings change the search', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('searchbox').fill('vjhjp b cjkywt ltym xeltcysq')
  await expect(page.getByRole('status')).toContainText('мороз и солнце день чудесный')
  await expect(page.getByRole('article').first()).toContainText('Александр Пушкин')
  await page.getByRole('searchbox').fill('щщщщщщ')
  await expect(page.getByText('Ничего похожего')).toBeVisible()
  await page.getByRole('searchbox').fill('абломов лежал на диване')
  await expect(page.getByRole('status')).toContainText('«обломов»')
  await page.getByText('Как искать').click()
  await page.getByLabel('прощать опечатки').uncheck()
  await expect(page.getByRole('status')).toContainText('Таких слов в книгах нет: абломов')
})

test('the shelf opens a book, and reading goes on from the same place', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('link', { name: 'Обломов', exact: false }).first().click()
  await expect(page.getByRole('heading', { level: 1, name: 'Обломов' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Кто где появляется' })).toBeVisible()
  await page.getByRole('link', { name: 'Читать', exact: true }).click()
  await expect(page.getByText('В Гороховой улице')).toBeVisible()
  await page.locator('[data-p="30"]').evaluate((e) => e.scrollIntoView())
  await expect.poll(() => page.evaluate(() => localStorage.getItem('polka-at-oblomov'))).toMatch(/^0:(29|3\d)$/)
  await page.locator('.bar a').click()
  await page.getByRole('link', { name: 'Читать дальше' }).click()
  await expect(page.locator('.marked')).toBeInViewport()
})

test('a selected piece is copied with its author and a link to the place', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  await page.goto('/read/karenina/0')
  const take = page.getByRole('button', { name: 'Скопировать цитату' })
  await expect(page.locator('[data-p]').first()).toBeVisible()
  await expect(take).toHaveCount(0)
  const n = await page.evaluate(() => {
    const p = [...document.querySelectorAll<HTMLElement>('[data-p]')].find((x) => x.textContent!.startsWith('Все счастливые семьи'))!
    getSelection()!.setBaseAndExtent(p.firstChild!, 0, p.firstChild!, 44)
    return p.dataset.p
  })
  await take.click()
  await expect(page.getByRole('button', { name: 'Скопировано' })).toBeVisible()
  const text = await page.evaluate(() => navigator.clipboard.readText())
  expect(text).toMatch(/^«Все счастливые семьи похожи друг на друга.*»\nЛев Толстой, «Анна Каренина»/)
  await page.goto(text.split('\n').at(-1)!)
  await expect(page.locator('.marked')).toHaveAttribute('data-p', n!)
})

test('a word shows where it is used', async ({ page }) => {
  await page.goto('/word/халатом')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('халат')
  await expect(page.getByRole('row').first()).toBeVisible()
  await page.goto('/word/смартфон')
  await expect(page.getByText('Такого слова в книгах нет')).toBeVisible()
})

test('the game counts right answers', async ({ page }) => {
  const answer = page.waitForResponse('**/api/quote')
  await page.goto('/guess')
  const { book } = await (await answer).json()
  const { books } = await (await page.request.get('/api/books')).json()
  await page.locator('li button', { hasText: `${books[book].title}${books[book].author}` }).click()
  await expect(page.getByText('Верно!')).toBeVisible()
  await expect(page.getByText('Угадано подряд: 1')).toBeVisible()
})

test('phone: nothing sticks out; the lamp turns the night on and it stays', async ({ browser }) => {
  const page = await (await browser.newContext({ viewport: { width: 360, height: 740 }, colorScheme: 'light' })).newPage()
  for (const path of ['/', '/?q=мороз', '/book/karenina', '/read/onegin/1', '/word/мороз', '/guess']) {
    await page.goto(path)
    await expect(page.getByRole('heading').first()).toBeVisible()
    expect(await page.evaluate(() => document.documentElement.scrollWidth), path).toBeLessThanOrEqual(360)
  }
  await page.getByRole('button', { name: 'Включить ночь' }).click()
  await page.reload()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
})
