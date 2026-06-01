import { expect, test } from '@playwright/test'
import { createTreeAndOpen, readBackendUp, registerAccount } from './helpers'

let backendUp = false

test.beforeAll(async ({ request }) => {
  backendUp = await readBackendUp(request)
})

test.describe('tree picker & editor (needs API)', () => {
  test('Keisti medį returns to picker and lists the tree', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    const login = `e2e_nav_${Date.now()}`
    const treeName = `Nav tree ${login}`

    await registerAccount(page, login, 'password123')
    await createTreeAndOpen(page, treeName)

    await page.getByRole('button', { name: 'Keisti medį' }).click()
    await expect(page.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).toBeVisible({ timeout: 15_000 })
    await expect(page.getByText(treeName, { exact: true })).toBeVisible()
  })

  test('can open a second tree and see its name in the header', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    const login = `e2e_two_${Date.now()}`
    await registerAccount(page, login, 'password123')

    await createTreeAndOpen(page, 'First tree')
    await page.getByRole('button', { name: 'Keisti medį' }).click()
    await expect(page.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).toBeVisible()

    await page.getByPlaceholder('Medžio pavadinimas').fill('Second tree')
    await page.getByRole('button', { name: 'Sukurti ir atidaryti' }).click()

    await expect(page.getByRole('button', { name: 'Keisti medį' })).toBeVisible({ timeout: 30_000 })
    await expect(page.locator('header').getByText('Second tree', { exact: false })).toBeVisible()
  })

  test('Atnaujinti reloads people list without leaving the editor', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    const login = `e2e_ref_${Date.now()}`
    await registerAccount(page, login, 'password123')
    await createTreeAndOpen(page, `Atnaujinti tree ${login}`)

    await page.getByRole('button', { name: 'Pridėti asmenį' }).click()
    await expect(page.getByRole('button', { name: 'Naujas Asmuo', exact: true })).toBeVisible({ timeout: 15_000 })

    await page.getByRole('button', { name: 'Atnaujinti' }).click()
    await expect(page.getByRole('button', { name: 'Keisti medį' })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Naujas Asmuo', exact: true })).toBeVisible({ timeout: 15_000 })
  })
})
