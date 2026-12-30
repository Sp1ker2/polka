import { readFileSync } from 'node:fs'
import { expect, test } from '@playwright/test'
import Ajv2020 from 'ajv/dist/2020.js'

// The running server is asked everything, and every answer must be exactly what the documentation promises.
const doc = JSON.parse(readFileSync('../web/public/docs/openapi.json', 'utf8'))
const ajv = new Ajv2020({ strict: false, allErrors: true })
ajv.addSchema({ $id: 'doc', components: doc.components })
function fits(path: string, code: number, answer: unknown, what: string) {
  const r = doc.paths[path].get.responses[code]
  expect(r, `${path} may answer ${code}`).toBeTruthy()
  const { schema } = (r.$ref ? doc.components.responses[r.$ref.split('/').pop()] : r).content['application/json']
  const check = ajv.compile(JSON.parse(JSON.stringify(schema).replaceAll('"#/components', '"doc#/components')))
  expect(check(answer), `${what}: ${ajv.errorsText(check.errors)}`).toBe(true)
}
interface Param { name: string; in: string; example?: unknown }

test('the answers are what the documentation promises', async ({ request }) => {
  for (const [path, { get }] of Object.entries(doc.paths) as [string, { get: { parameters?: Param[] } }][]) {
    const of = (where: string) => (get.parameters ?? []).filter((p) => p.in === where && p.example !== undefined)
    const url = of('path').reduce((u, p) => u.replace(`{${p.name}}`, String(p.example)), path)
    const answer = await request.get(url, { params: Object.fromEntries(of('query').map((p) => [p.name, String(p.example)])) })
    expect(answer.status(), url).toBe(200)
    fits(path, 200, await answer.json(), url)
  }
  // Every kind of a word and of a reason, all the settings, and the edges.
  for (const [params, code] of [
    [{ q: '' }, 200], [{ q: 'щщщщщщ' }, 200], [{ q: 'htdt nf cnjuyt' }, 200], [{ q: 'шевченко -мати' }, 200], [{ q: 'кайдаш сид' }, 200],
    [{ q: '"пятами з Трої накивав він швидко поробивши човни"', book: 'eneida' }, 200],
    [{ q: 'козак', author: 'Тарас Шевченко', offset: '10', noforms: '1', notypos: '1', noorder: '1' }, 200],
    [{ q: 'козак', offset: '200' }, 200], [{ q: 'козак', offset: '201' }, 400], [{ q: 'я'.repeat(301) }, 400],
  ] as [Record<string, string>, number][]) {
    const answer = await request.get('/api/search', { params })
    expect(answer.status(), JSON.stringify(params)).toBe(code)
    fits('/api/search', code, await answer.json(), JSON.stringify(params))
  }
  const { books } = await (await request.get('/api/books')).json()
  for (const { id } of books.slice(0, 20)) fits('/api/books/{book}/facts', 200, await (await request.get(`/api/books/${id}/facts`)).json(), id)
  for (const [path, url] of [['/api/word', '/api/word?w=смартфон'], ['/api/books/{book}/{chapter}', '/api/books/eneida/99'], ['/api/books/{book}/facts', '/api/books/nema/facts']] as const) {
    const answer = await request.get(url)
    expect(answer.status(), url).toBe(404)
    fits(path, 404, await answer.json(), url)
  }
})

test('the page of the documentation sends a request', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('link', { name: 'API', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'API Полиці' })).toBeVisible()
  const search = page.locator('#search')
  await search.getByText('Спробувати').click()
  await search.getByRole('button', { name: 'Надіслати' }).click()
  await expect(search.locator('.answer .ok')).toHaveText(/^200/)
  await expect(search.locator('.answer pre')).toContainText('моторний')
})
