import { expect, test } from '@playwright/test'
import { createTreeAndOpen, readBackendUp, registerAccount } from './helpers'

let backendUp = false

test.beforeAll(async ({ request }) => {
  backendUp = await readBackendUp(request)
})

test.describe('session persistence', () => {
  test('after reload, user stays signed in and trees remain listed', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    const login = `e2e_reload_${Date.now()}`
    const treeName = `Reload tree ${login}`

    await registerAccount(page, login, 'password123')
    await createTreeAndOpen(page, treeName)
    await expect(page.getByRole('button', { name: 'Keisti medį' })).toBeVisible()

    await page.reload()
    await expect(page.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).toBeVisible({ timeout: 30_000 })
    await expect(page.getByText(treeName, { exact: true })).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).not.toBeVisible()
  })
})
