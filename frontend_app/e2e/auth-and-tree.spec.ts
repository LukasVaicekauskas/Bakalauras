import { expect, test } from '@playwright/test'
import { createTreeAndOpen, readBackendUp, registerAccount } from './helpers'

let backendUp = false

test.beforeAll(async ({ request }) => {
  backendUp = await readBackendUp(request)
})

test.describe('full-stack smoke', () => {
  test('register, create tree, add person', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. `docker compose up -d` from repo root).')

    const login = `e2e_${Date.now()}`
    const password = 'password123'

    await registerAccount(page, login, password)
    await createTreeAndOpen(page, `Playwright tree ${login}`)
    await expect(page.getByRole('button', { name: 'Pridėti asmenį' })).toBeVisible()

    await page.getByRole('button', { name: 'Pridėti asmenį' }).click()
    // "Naujas Asmuo" appears in both the People list row and the graph node label - target the list row button.
    await expect(page.getByRole('button', { name: 'Naujas Asmuo', exact: true })).toBeVisible({
      timeout: 15_000,
    })
  })
})
