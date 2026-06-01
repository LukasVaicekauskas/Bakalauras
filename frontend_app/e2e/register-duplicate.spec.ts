import { expect, test } from '@playwright/test'
import { readBackendUp, registerAccount } from './helpers'

let backendUp = false

test.beforeAll(async ({ request }) => {
  backendUp = await readBackendUp(request)
})

test.describe('register conflicts', () => {
  test('cannot register the same username twice', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    const login = `e2e_dup_${Date.now()}`
    await registerAccount(page, login, 'password123')

    await page.getByRole('button', { name: 'Atsijungti' }).click()
    await expect(page.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeVisible({ timeout: 15_000 })

    await page.getByRole('button', { name: 'Neturite paskyros? Registruotis' }).click()
    await page.getByLabel('Vartotojo vardas').fill(login)
    await page.getByLabel('Slaptažodis (mažiausiai 8 simboliai)', { exact: false }).fill('password123')
    await page.getByLabel('Pakartokite slaptažodį').fill('password123')
    await page.getByRole('button', { name: 'Registruotis' }).click()

    await expect(page.getByText(/vartotojo vardas jau užimtas/i)).toBeVisible({ timeout: 15_000 })
    await expect(page.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).not.toBeVisible()
  })
})
