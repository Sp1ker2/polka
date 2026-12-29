import { expect, test as base, type Page } from '@playwright/test'

// Nothing may break behind the scenes: no errors, no lost files, no other sites.
const test = base.extend<{ quiet: string[] }>({
  quiet: [async ({ page, baseURL }, use) => {
    const wrong: string[] = []
    page.on('pageerror', (e) => wrong.push(String(e)))
    page.on('console', (m) => m.type() === 'error' && !m.text().includes('404') && wrong.push(m.text()))
    page.on('response', (r) => r.status() >= 400 && !r.request().isNavigationRequest() && wrong.push(`${r.status()} ${r.url()}`))
    page.on('request', (r) => /^https?:/.test(r.url()) && !r.url().startsWith(new URL('/', baseURL).href) && wrong.push(r.url()))
    await use(wrong)
    expect(wrong).toEqual([])
  }, { auto: true }],
})
const ready = (page: Page) => expect(page.getByText('Работает в вашем браузере, без сервера')).toBeVisible()

test('a phrase remembered badly finds the book, the book opens at the place', async ({ page }) => {
  await page.goto('./')
  await expect(page.getByRole('link', { name: 'Обломов' }).first()).toBeVisible()
  await page.getByRole('searchbox').fill('все счасливые семьи похожы')
  const first = page.getByRole('article').first()
  await expect(first).toContainText('Анна Каренина')
  await expect(page.getByRole('status')).toContainText('«счастливые» вместо «счасливые»')
  await ready(page)
  await first.getByText('Почему нашлось').click()
  await expect(first.getByRole('row', { name: /счасливые/ })).toContainText('похоже')
  await first.getByRole('link', { name: 'Анна Каренина' }).click()
  await expect(page).toHaveURL(/\/polka\/read\/karenina\/0/)
  await expect(page.locator('.marked')).toContainText('Все счастливые семьи похожи друг на друга')
  await page.goBack()
  await page.getByRole('button', { name: 'Показать ещё' }).or(page.getByRole('article').first()).first().waitFor()
  await page.getByRole('searchbox').fill('vjhjp b cjkywt ltym xeltcysq')
  await expect(page.getByRole('status')).toContainText('мороз и солнце день чудесный')
  await expect(page.getByRole('article').first()).toContainText('Александр Пушкин')
})

test('the steps of docs/guide.json work', async ({ page }) => {
  await page.goto('./')
  await expect(page.getByText('Загружаем поиск')).toBeVisible()
  await ready(page)
  await page.getByRole('button', { name: 'все счасливые семьи похожы' }).click()
  const first = page.getByRole('article').first()
  await expect(first).toContainText('Анна Каренина')
  await first.getByText('Почему нашлось').click()
  await expect(first.getByRole('row').first()).toBeVisible()
  await first.getByRole('link', { name: 'Анна Каренина' }).click()
  await expect(page.locator('.marked')).toBeInViewport()
  await page.getByRole('link', { name: 'Полка' }).click()
  await page.getByRole('link', { name: 'Война и мир' }).first().click()
  await expect(page.getByRole('heading', { name: 'Кто где появляется' })).toBeVisible()
  await page.getByRole('link', { name: 'Угадай книгу' }).click()
  await page.locator('li button').first().click()
  await expect(page.locator('.end')).toBeVisible()
})

test('what is typed fast is searched once, the last one wins', async ({ page }) => {
  await page.goto('./')
  await page.getByRole('searchbox').pressSequentially('обломов лежал на диване', { delay: 130 })
  await expect(page.getByRole('article').first()).toContainText('Обломов')
  await expect(page.getByRole('searchbox')).toHaveValue('обломов лежал на диване')
})

test('a link to any place opens it, and reading needs no search', async ({ page }) => {
  const files: string[] = []
  page.on('request', (r) => files.push(r.url()))
  await page.goto('read/karenina/0?p=0')
  await expect(page.locator('.marked')).toBeVisible()
  expect(files.filter((f) => f.endsWith('/index.gz'))).toEqual([])
  await page.reload()
  await expect(page.locator('.marked')).toBeVisible()
  await page.goto('word/халатом')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('халат')
  await page.goto('book/oblomov')
  await expect(page.getByRole('heading', { name: 'Кто где появляется' })).toBeVisible()
  await page.goto('nowhere')
  await expect(page.getByRole('heading', { name: 'Такой книги на полке нет' })).toBeVisible()
})

test('the game gives a quotation and tells the answer', async ({ page }) => {
  await page.goto('guess')
  await expect(page.locator('blockquote')).toBeVisible()
  await page.locator('li button').first().click()
  await expect(page.getByRole('link', { name: 'Открыть это место' })).toBeVisible()
})

base('a lost connection is explained, and the search goes on after it', async ({ page }) => {
  let lost = true
  await page.route('**/index.gz', (r) => (lost ? r.abort() : r.continue()))
  await page.goto('./?q=' + encodeURIComponent('кавалергарда век недолог'))
  await expect(page.getByRole('alert')).toContainText('Поиск не загрузился')
  await expect(page.getByRole('link', { name: 'Обломов' }).first()).toBeVisible()
  lost = false
  await page.getByRole('button', { name: 'Повторить' }).click()
  await expect(page.getByRole('status')).toContainText('Просмотрено')
  await expect(page.getByRole('alert')).toHaveCount(0)

  lost = true
  await page.route('**/polka.wasm.gz', (r) => (lost ? r.abort() : r.continue()))
  await page.goto('./')
  await expect(page.getByRole('alert')).toContainText('Не удалось загрузить библиотеку')
  lost = false
  await page.getByRole('button', { name: 'Повторить' }).click()
  await page.getByRole('searchbox').fill('мороз и солнце')
  await expect(page.getByRole('article').first()).toBeVisible()
})

for (const colorScheme of ['light', 'dark'] as const) {
  test(`nothing sticks out on any screen, ${colorScheme}`, async ({ page }) => {
    await page.emulateMedia({ colorScheme })
    for (const width of [320, 390, 1280]) {
      await page.setViewportSize({ width, height: 740 })
      for (const path of ['', '?q=мороз', 'book/karenina', 'read/onegin/1', 'word/мороз', 'guess']) {
        await page.goto('./' + path)
        await expect(page.getByRole('heading').first()).toBeVisible()
        await ready(page)
        if (process.env.SHOTS) await page.screenshot({ path: `${process.env.SHOTS}/polka-${colorScheme}-${width}-${path.replace(/\W/g, '') || 'home'}.png` })
        expect(await page.evaluate(() => document.documentElement.scrollWidth), `${width} ${path}`).toBeLessThanOrEqual(width)
      }
    }
  })
}

test('works inside a frame of the portfolio', async ({ page, baseURL }) => {
  await page.route('**/polka/frame', (r) => r.fulfill({ contentType: 'text/html', body: `<iframe src="${baseURL}" width="380" height="700"></iframe>` }))
  await page.goto('frame')
  const frame = page.frameLocator('iframe')
  await frame.getByRole('searchbox').fill('тварь дрожащая или право имею')
  await expect(frame.getByRole('article').first()).toContainText('Преступление и наказание')
  await expect(frame.getByRole('link', { name: 'Все проекты' })).toHaveAttribute('target', '_top')
})
