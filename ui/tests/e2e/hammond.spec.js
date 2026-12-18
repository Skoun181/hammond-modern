import { expect, test } from '@playwright/test'

function field(page, title) {
  return page.locator('.field').filter({ has: page.getByText(title, { exact: true }) })
}

test('sets up Hammond, fills from a fuel receipt and exports a backup', async ({ page }) => {
  const errors = []
  page.on('pageerror', error => errors.push(error.message))
  const email = 'browser-fixture@example.com'
  const password = 'browser-fixture-password-123'

  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Hammond Modern einrichten' })).toBeVisible()
  await field(page, 'Name').locator('input').fill('Testkonto')
  await page.locator('input[type=email]').fill(email)
  await page.locator('input[type=password]').fill(password)
  await page.getByRole('button', { name: 'Admin-Konto erstellen' }).click()
  await expect(page).toHaveURL(/\/login$/, { timeout: 20_000 })
  await page.locator('input[type=email]').fill(email)
  await page.locator('input[type=password]').fill(password)
  await page.locator('form [type=submit]').click()
  await expect(page.getByRole('heading', { name: 'Dein Dashboard' })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Dein Dashboard' })).toBeVisible()

  await page.route('**/api/vehicle-models?*', route => route.fulfill({ json: { models: ['Corsa'] } }))
  await page.goto('/vehicles/create')
  const form = page.locator('form')
  await form.locator('input[type=text]').nth(0).fill('Testfahrzeug')
  await form.locator('input[type=text]').nth(1).fill('TEST-123')
  await form.locator('select').nth(0).selectOption({ index: 1 })
  await form.locator('select').nth(1).selectOption({ index: 1 })
  await form.getByPlaceholder('Marke suchen oder eingeben').fill('Opel')
  await form.getByPlaceholder('Modell auswählen oder eingeben').fill('Corsa')
  const created = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/api/vehicles' && response.request().method() === 'POST')
  await form.locator('[type=submit]').click()
  const result = await created
  expect(result.status()).toBe(201)
  const vehicle = await result.json()
  await page.goto(`/vehicles/${vehicle.id}`)
  await expect(page.getByText('Testfahrzeug', { exact: false }).first()).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Statistiken' })).toBeVisible()
  await expect(page.locator('canvas')).toBeVisible()

  await page.goto(`/vehicles/${vehicle.id}/fillup`)
  await page.clock.setFixedTime(new Date(2025, 9, 14, 8))
  await page.route('**/api/receipts/recognize', route => route.fulfill({ json: {
    suggestions: {
      date: '2025-10-14', fillingStation: 'JET Tankstelle Musterstadt', fuelSubType: 'Super',
      fuelQuantity: 38.45, perUnitPrice: 1.799, totalAmount: 69.17, amountEstimated: false,
    },
  } }))
  await page.locator('#receipt-camera').setInputFiles({
    name: 'tankbeleg.png',
    mimeType: 'image/png',
    buffer: Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+a0yQAAAAASUVORK5CYII=', 'base64'),
  })
  await expect(page.getByText('Erkannt: Tankstelle, Datum, Kraftstoffsorte, Liter, Preis/Liter, Gesamtbetrag.')).toBeVisible()
  await expect(field(page, 'Kraftstoffsorte').locator('input')).toHaveValue('Super')
  await expect(field(page, 'Getankte Menge*').locator('input')).toHaveValue('38.45')
  await expect(field(page, 'Preis pro Lt*').locator('input')).toHaveValue('1.799')
  await expect(field(page, 'Gesamtbetrag').locator('input')).toHaveValue('69.17')
  await expect(field(page, 'Tankstelle').locator('input')).toHaveValue('JET Tankstelle Musterstadt')
  await expect(field(page, 'Aktueller Kilometerstand').locator('input')).toHaveValue('')
  const uploadedPDF = page.waitForRequest(request => request.url().endsWith('/api/receipts/recognize'))
  await page.locator('#receipt-file').setInputFiles({
    name: 'tankbeleg.pdf',
    mimeType: 'application/pdf',
    buffer: Buffer.from('%PDF-1.4\n'),
  })
  expect((await uploadedPDF).postData()).toContain('filename="tankbeleg.pdf"')
  await expect(page.getByText('Erkannt: Tankstelle, Datum, Kraftstoffsorte, Liter, Preis/Liter, Gesamtbetrag.')).toBeVisible()
  await page.clock.setFixedTime(new Date())

  // Manual entry must retain the vehicle's numeric litre enum (0) without
  // requiring the user to select it again, and actually reach the Go API.
  await page.goto(`/vehicles/${vehicle.id}/fillup`)
  const unit = page.getByRole('combobox', { name: 'Mengeneinheit' })
  await expect(unit).toHaveValue('0')
  await expect(unit.locator('option:checked')).toHaveText('Litre')
  await field(page, 'Kraftstoffsorte').locator('input').fill('Super E5')
  await field(page, 'Getankte Menge*').locator('input').fill('44.72')
  await field(page, 'Preis pro Lt*').locator('input').fill('1.789')
  await field(page, 'Aktueller Kilometerstand').locator('input').fill('12345')
  await expect(field(page, 'Gesamtbetrag').locator('input')).toHaveValue('80')
  const saved = page.waitForResponse(response =>
    new URL(response.url()).pathname === `/api/vehicles/${vehicle.id}/fillups` && response.request().method() === 'POST')
  await page.locator('.hm-fillup-form [type=submit]').click()
  const fillupResult = await saved
  expect(fillupResult.status()).toBe(201)
  const payload = fillupResult.request().postDataJSON()
  expect(payload.fuelUnit).toBe(0)
  expect(payload.fuelQuantity).toBe(44.72)
  expect(payload.perUnitPrice).toBe(1.789)
  await expect(unit).toHaveValue('0')
  await expect(field(page, 'Erfasst von').locator('select')).not.toHaveValue('')

  await page.goto('/settings')
  const info = page.getByRole('region', { name: 'Weitere Informationen' })
  await expect(info).toContainText('Installierte Version v')
  const originalViewport = page.viewportSize()
  for (const width of [1440, 390]) {
    await page.setViewportSize({ width, height: 844 })
    const home = await page.locator('#home-assistant').boundingBox()
    const sso = await page.locator('#sso').boundingBox()
    const backup = await page.locator('#backup').boundingBox()
    const project = await info.boundingBox()
    expect(Math.abs(home.x - project.x)).toBeLessThan(1)
    expect(Math.abs(sso.x + sso.width - project.x - project.width)).toBeLessThan(1)
    expect(Math.abs(home.width - sso.width)).toBeLessThan(1)
    expect(project.y - backup.y - backup.height).toBeGreaterThan(10)
    if (width === 390) expect(sso.y).toBeGreaterThan(home.y + home.height)
    else expect(sso.y).toBe(home.y)
  }
  await page.setViewportSize(originalViewport)
  for (const [label, template] of [
    ['Fehler melden', 'bug_report.md'],
    ['Neue Funktion vorschlagen', 'feature_request.md'],
    ['Verbesserung vorschlagen', 'improvement_request.md'],
  ]) {
    await expect(info.getByRole('link', { name: label })).toHaveAttribute('href',
      'https://github.com/Skoun181/hammond-modern/issues/new?template=' + template)
  }
  await expect(page.getByRole('heading', { name: 'Home Assistant', exact: true })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'SSO / authentik', exact: true })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Backup & Umzug', exact: true })).toBeVisible()
  await expect(page.locator('#sso')).toContainText('Nicht eingerichtet')
  const identity = await (await page.request.get('/api/integrations/oidc/settings')).json()
  expect(identity.localEmail).toBe(email)
  expect(identity.localUserId).toBeTruthy()
  await expect(page.locator('#settings-hammond-user-id')).toHaveValue(identity.localUserId)
  await expect(page.locator('#settings-hammond-user-id')).toHaveAttribute('readonly', '')
  await page.getByRole('link', { name: 'Hilfe zu Home Assistant' }).click()
  await expect(page).toHaveURL(/\/help\/home-assistant$/)
  await expect(page.getByRole('heading', { name: 'Home Assistant einrichten' })).toBeVisible()
  await page.getByRole('link', { name: 'Zurück zu Settings', exact: true }).last().click()
  await page.getByRole('link', { name: 'Hilfe zur Einrichtung von SSO' }).click()
  await expect(page).toHaveURL(/\/help\/sso$/)
  await expect(page.getByRole('heading', { name: 'authentik (OIDC) einrichten' })).toBeVisible()
  await expect(page.locator('#help-hammond-user-id')).toHaveValue(identity.localUserId)
  await expect(page.locator('#help-hammond-user-id')).toHaveAttribute('readonly', '')
  await expect(page.locator('main')).not.toContainText('PetDiary')

  await page.goto('/admin/backup')
  await expect(page).toHaveURL(/\/settings#backup$/)
  const [download] = await Promise.all([
    page.waitForEvent('download'),
    page.getByRole('button', { name: /Backup herunterladen/i }).click(),
  ])
  expect(download.suggestedFilename()).toMatch(/\.zip$/)
  expect(errors).toEqual([])
})
