import { chromium } from 'playwright-core'
import assert from 'node:assert/strict'

const browser = await chromium.launch({ channel: 'chrome' })
const api = 'http://127.0.0.1:5173'
const demo = 'http://127.0.0.1:5174'
const page = await browser.newPage()
page.setDefaultTimeout(12000)
const errors = []
page.on('pageerror', e => errors.push(e.message))
await page.addInitScript(() => localStorage.setItem('qadam:actor', 'demo-business-1'))
try {
  for (const route of ['/login', '/register', '/delivery/example', '/tasks/new?interview=1']) {
    await page.goto(demo + route)
    await page.waitForFunction(() => document.querySelector('#app')?.innerText.length > 80)
    console.log('Demo mounted', route)
  }
  for (const width of [390, 1440]) {
    await page.setViewportSize({ width, height: 900 })
    await page.goto(api + '/tasks/new?interview=1')
    const section = page.locator('section').filter({ hasText: 'Свой вариант' }).last()
    const channel = name => page.locator('label.pick').filter({ hasText: name })
    await channel('WhatsApp').waitFor()
    for (const name of ['WhatsApp', 'Instagram']) {
      if (!(await channel(name).locator('input').isChecked())) await channel(name).click()
    }
    await section.locator('label textarea').first().fill('По телефону')
    await page.screenshot({ path: 'stage-' + width + '.png', fullPage: true })
    const stored = page.waitForResponse(r => r.url().includes('/api/interviews/') && r.request().method() === 'PUT')
    const guidance = page.waitForResponse(r => r.url().endsWith('/api/ai/interview'))
    await section.getByRole('button', { name: 'Далее', exact: true }).click()
    const response = await stored
    assert.equal(response.status(), 200)
    const data = (await response.json()).data.state
    assert.deepEqual(data.answers.process.choices, ['whatsapp', 'instagram'])
    assert.equal(data.answers.process.text, 'По телефону')
    assert.equal((await guidance).status(), 200)
    await channel('Бариста').waitFor()
    await page.reload()
    await channel('WhatsApp').waitFor()
    assert.equal(await channel('Instagram').locator('input').isChecked(), true)
    assert.equal(await section.locator('label textarea').first().inputValue(), 'По телефону')
    const denied = await page.request.get(response.url())
    assert.equal(denied.status(), 401)
    const stale = await page.request.put(response.url(), {
      headers: { 'X-Demo-Actor': 'business:10000000-0000-4000-8000-000000000001' },
      data: { ...data, revision: data.revision - 1 },
    })
    assert.equal(stale.status(), 409)
    await page.route('**/api/interviews/*', route => route.abort('failed'), { times: 1 })
    await section.locator('label textarea').first().fill('Всё вручную')
    await section.getByRole('button', { name: 'Далее', exact: true }).click()
    await page.getByText('Не удалось синхронизировать интервью.', { exact: false }).waitFor()
    await page.getByRole('button', { name: 'Повторить', exact: true }).click()
    await channel('Заказы теряются').waitFor()
    await section.getByRole('button', { name: 'Назад', exact: true }).click()
    await channel('WhatsApp').waitFor()
    assert.equal(await section.locator('label textarea').first().inputValue(), 'Всё вручную')
    await page.reload()
    await channel('WhatsApp').waitFor()
    assert.equal(await section.locator('label textarea').first().inputValue(), 'Всё вручную')
    console.log('API save, guidance, reload, 401, 409, retry and back passed', width)
  }
  assert.deepEqual(errors, [])
} catch (e) {
  console.log('Browser errors', errors, (await page.locator('body').innerText()).slice(0, 800))
  await page.screenshot({ path: 'stage-failure.png' })
  throw e
} finally {
  await browser.close()
}
