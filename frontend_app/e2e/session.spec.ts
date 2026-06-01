import { expect, test } from '@playwright/test'
import { createTreeAndOpen, loginAccount, readBackendUp, registerAccount } from './helpers'

let backendUp = false

test.beforeAll(async ({ request }) => {
  backendUp = await readBackendUp(request)
})

test.describe('session (needs API)', () => {
  test('logout from editor then sign in again', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    const login = `e2e_sess_${Date.now()}`
    const password = 'password123'

    await registerAccount(page, login, password)
    await createTreeAndOpen(page, `Session tree ${login}`)

    await page.locator('header').getByRole('button', { name: 'Atsijungti' }).click()
    await expect(page.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeVisible({ timeout: 15_000 })

    await loginAccount(page, login, password)
    await expect(page.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).toBeVisible()
    await expect(page.getByText(`Session tree ${login}`, { exact: false })).toBeVisible()
  })

  test('sign in with wrong password shows an error', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    const login = `e2e_bad_${Date.now()}`
    const password = 'password123'

    await registerAccount(page, login, password)
    await page.getByRole('button', { name: 'Atsijungti' }).click()
    await expect(page.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeVisible({ timeout: 15_000 })

    await page.goto('/')
    await page.getByLabel('Vartotojo vardas').fill(login)
    await page.getByLabel('Slaptažodis (mažiausiai 8 simboliai)', { exact: false }).fill('wrong-password-xyz')
    await page.getByRole('button', { name: 'Prisijungti' }).click()
    await expect(page.getByText(/neteisingas vartotojo vardas arba slaptažodis/i)).toBeVisible({ timeout: 15_000 })
  })
})
