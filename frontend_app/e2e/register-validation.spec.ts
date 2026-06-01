import { expect, test } from '@playwright/test'
import { readBackendUp } from './helpers'

let backendUp = false

test.beforeAll(async ({ request }) => {
  backendUp = await readBackendUp(request)
})

test.describe('register API validation (needs API)', () => {
  test('short username shows server validation message', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    await page.goto('/')
    await page.getByRole('button', { name: 'Neturite paskyros? Registruotis' }).click()
    await page.getByLabel('Vartotojo vardas').fill('ab')
    await page.getByLabel('Slaptažodis (mažiausiai 8 simboliai)', { exact: false }).fill('password123')
    await page.getByLabel('Pakartokite slaptažodį').fill('password123')
    await page.getByRole('button', { name: 'Registruotis' }).click()

    await expect(page.getByText(/neteisingas vartotojo vardas/i)).toBeVisible({ timeout: 15_000 })
    await expect(page.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).not.toBeVisible()
  })
})
