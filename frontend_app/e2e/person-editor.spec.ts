import { expect, test } from '@playwright/test'
import { createTreeAndOpen, readBackendUp, registerAccount } from './helpers'

let backendUp = false

test.beforeAll(async ({ request }) => {
  backendUp = await readBackendUp(request)
})

test.describe('person editor', () => {
  test('select person, edit given name, save updates the people list', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    const login = `e2e_edit_${Date.now()}`
    await registerAccount(page, login, 'password123')
    await createTreeAndOpen(page, `Redaguoti tree ${login}`)

    await page.getByRole('button', { name: 'Pridėti asmenį' }).click()
    await expect(page.getByRole('button', { name: 'Naujas Asmuo', exact: true })).toBeVisible({ timeout: 15_000 })
    await page.getByRole('button', { name: 'Naujas Asmuo', exact: true }).click()

    const detail = page.locator('aside').nth(1)
    await expect(detail.getByRole('heading', { name: 'Asmuo' })).toBeVisible()
    await detail.getByLabel('Vardas').fill('Marie')
    await detail.getByRole('button', { name: 'Išsaugoti' }).click()

    await expect(page.getByRole('button', { name: 'Marie Asmuo', exact: true })).toBeVisible({ timeout: 15_000 })
  })

  test('delete selected person after confirming', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    const login = `e2e_del_${Date.now()}`
    await registerAccount(page, login, 'password123')
    await createTreeAndOpen(page, `Ištrinti person tree ${login}`)

    await page.getByRole('button', { name: 'Pridėti asmenį' }).click()
    await expect(page.getByRole('button', { name: 'Naujas Asmuo', exact: true })).toBeVisible({ timeout: 15_000 })
    await page.getByRole('button', { name: 'Naujas Asmuo', exact: true }).click()

    page.once('dialog', (d) => d.accept())
    await page.getByRole('button', { name: 'Ištrinti asmenį' }).click()

    await expect(page.getByText('Dar nėra asmenų – naudokite Pridėti asmenį')).toBeVisible({ timeout: 15_000 })
  })
})
