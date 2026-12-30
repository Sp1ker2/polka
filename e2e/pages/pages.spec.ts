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
const ready = (page: Page) => expect(page.getByText('Працює у вашому браузері, без сервера')).toBeVisible()

test('a phrase remembered badly finds the book, the book opens at the place', async ({ page }) => {
  await page.goto('./')
  await expect(page.getByRole('link', { name: 'Кайдашева сім’я' }).first()).toBeVisible()
  await page.getByRole('searchbox').fill('еней був парубак маторний')
  const first = page.getByRole('article').first()
  await expect(first).toContainText('Енеїда')
  await expect(page.getByRole('status')).toContainText('«моторний» замість «маторний»')
  await ready(page)
  await first.getByText('Чому знайшлося').click()
  await expect(first.getByRole('row', { name: /маторний/ })).toContainText('схоже')
  await first.getByRole('link', { name: 'Енеїда' }).click()
  await expect(page).toHaveURL(/\/polka\/read\/eneida\/0/)
  await expect(page.locator('.marked')).toContainText('Еней був парубок моторний')
  await page.goBack()
  await page.getByRole('button', { name: 'Показати ще' }).or(page.getByRole('article').first()).first().waitFor()
  await page.getByRole('searchbox').fill('htdt nf cnjuyt lysgh ibhjrbq')
  await expect(page.getByRole('status')).toContainText('реве та стогне дніпр широкий')
  await expect(page.getByRole('article').first()).toContainText('Тарас Шевченко')
})

test('the steps of docs/guide.json work', async ({ page }) => {
  await page.goto('./')
  await expect(page.getByText('Завантажуємо пошук')).toBeVisible()
  await ready(page)
  await page.getByRole('button', { name: 'еней був парубак маторний' }).click()
  const first = page.getByRole('article').first()
  await expect(first).toContainText('Енеїда')
  await first.getByText('Чому знайшлося').click()
  await expect(first.getByRole('row').first()).toBeVisible()
  await first.getByRole('link', { name: 'Енеїда' }).click()
  await expect(page.locator('.marked')).toBeInViewport()
  await page.getByRole('link', { name: 'Полиця' }).click()
  await page.getByRole('link', { name: 'Кайдашева сім’я' }).first().click()
  await expect(page.getByRole('heading', { name: 'Хто де з’являється' })).toBeVisible()
  await page.getByRole('link', { name: 'Вгадай книгу' }).click()
  await page.locator('li button').first().click()
  await expect(page.locator('.end')).toBeVisible()
})

test('what is typed fast is searched once, the last one wins', async ({ page }) => {
  await page.goto('./')
  await page.getByRole('searchbox').pressSequentially('кайдашиха лаялась з мотрею', { delay: 130 })
  await expect(page.getByRole('article').first()).toContainText('Кайдашева сім’я')
  await expect(page.getByRole('searchbox')).toHaveValue('кайдашиха лаялась з мотрею')
})

test('a link to any place opens it, and reading needs no search', async ({ page }) => {
  const files: string[] = []
  page.on('request', (r) => files.push(r.url()))
  await page.goto('read/eneida/0?p=0')
  await expect(page.locator('.marked')).toBeVisible()
  expect(files.filter((f) => f.endsWith('/index.gz'))).toEqual([])
  await page.reload()
  await expect(page.locator('.marked')).toBeVisible()
  await page.goto('word/парубком')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('парубок')
  await page.goto('book/kaidash')
  await expect(page.getByRole('heading', { name: 'Хто де з’являється' })).toBeVisible()
  await page.goto('nowhere')
  await expect(page.getByRole('heading', { name: 'Такої книги на полиці немає' })).toBeVisible()
})

test('the game gives a quotation and tells the answer', async ({ page }) => {
  await page.goto('guess')
  await expect(page.locator('blockquote')).toBeVisible()
  await page.locator('li button').first().click()
  await expect(page.getByRole('link', { name: 'Відкрити це місце' })).toBeVisible()
})

base('a lost connection is explained, and the search goes on after it', async ({ page }) => {
  let lost = true
  await page.route('**/index.gz', (r) => (lost ? r.abort() : r.continue()))
  await page.goto('./?q=' + encodeURIComponent('лупайте сю скалу'))
  await expect(page.getByRole('alert')).toContainText('Пошук не завантажився')
  await expect(page.getByRole('link', { name: 'Кайдашева сім’я' }).first()).toBeVisible()
  lost = false
  await page.getByRole('button', { name: 'Повторити' }).click()
  await expect(page.getByRole('status')).toContainText('Переглянуто')
  await expect(page.getByRole('alert')).toHaveCount(0)

  lost = true
  await page.route('**/polka.wasm.gz', (r) => (lost ? r.abort() : r.continue()))
  await page.route('**/shelf.json.gz', (r) => (lost ? r.abort() : r.continue()))
  await page.goto('./')
  await expect(page.getByRole('alert')).toContainText('Не вдалося завантажити бібліотеку')
  lost = false
  await page.getByRole('button', { name: 'Повторити' }).click()
  await page.getByRole('searchbox').fill('реве та стогне')
  await expect(page.getByRole('article').first()).toBeVisible()
})

test('the page is there before the engine, and nothing jumps when it comes', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.addInitScript(() => {
    const w = window as unknown as { jumps: number }
    w.jumps = 0
    new PerformanceObserver((l) => l.getEntries().forEach((e) => { w.jumps += (e as unknown as { value: number }).value })).observe({ type: 'layout-shift', buffered: true })
  })
  let come = () => {}
  const late = new Promise<void>((r) => (come = r))
  await page.route('**/polka.wasm.gz', async (r) => { await late; await r.continue() })
  await page.goto('./')
  await expect(page.getByRole('searchbox')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Кайдашева сім’я' }).first()).toBeVisible()
  come()
  await ready(page)
  expect(await page.evaluate(() => (window as unknown as { jumps: number }).jumps)).toBeLessThan(0.05)
})

for (const colorScheme of ['light', 'dark'] as const) {
  test(`nothing sticks out on any screen, ${colorScheme}`, async ({ page }) => {
    await page.emulateMedia({ colorScheme })
    for (const width of [320, 390, 1280]) {
      await page.setViewportSize({ width, height: 740 })
      for (const path of ['', '?q=козак', 'book/eneida', 'read/kobzar/1', 'word/козак', 'guess']) {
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
  await frame.getByRole('searchbox').fill('люди дивуються чому я весела')
  await expect(frame.getByRole('article').first()).toContainText('Інститутка')
  await expect(frame.getByRole('link', { name: 'Усі проєкти' })).toHaveAttribute('target', '_top')
})

base('the description of the API is published too, and says that there is no server here', async ({ page }) => {
  await page.goto('./')
  await page.getByRole('link', { name: 'API', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'API Полиці' })).toBeVisible()
  await expect(page.locator('article')).toHaveCount(6)
  await expect(page.getByText('Адреса: http://localhost:8115')).toBeVisible()
  await expect(page.getByText('Спробувати')).toHaveCount(0)
})
