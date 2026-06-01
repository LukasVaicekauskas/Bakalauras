import { expect, test } from '@playwright/test'
import { createTreeAndOpen, readBackendUp, registerAccount } from './helpers'

let backendUp = false

test.beforeAll(async ({ request }) => {
  backendUp = await readBackendUp(request)
})

test.describe('toolbar & side utilities', () => {
  test('Eksportuoti GEDCOM shows success notice', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    const login = `e2e_ged_${Date.now()}`
    await registerAccount(page, login, 'password123')
    await createTreeAndOpen(page, `GED tree ${login}`)

    await page.getByRole('button', { name: 'Eksportuoti GEDCOM' }).click()
    await expect(page.getByText('GEDCOM failas atsisiųstas.')).toBeVisible({ timeout: 20_000 })
  })

  test('people search filters the list', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    const login = `e2e_find_${Date.now()}`
    await registerAccount(page, login, 'password123')
    await createTreeAndOpen(page, `Search tree ${login}`)

    await page.getByRole('button', { name: 'Pridėti asmenį' }).click()
    await expect(page.getByRole('button', { name: 'Naujas Asmuo', exact: true })).toBeVisible({ timeout: 15_000 })
    await page.getByRole('button', { name: 'Naujas Asmuo', exact: true }).click()
    const detail = page.locator('aside').nth(1)
    await detail.getByLabel('Vardas').fill('Zara')
    await detail.getByLabel('Pavardė').fill('Jones')
    await detail.getByRole('button', { name: 'Išsaugoti' }).click()
    await expect(page.getByRole('button', { name: 'Zara Jones', exact: true })).toBeVisible({ timeout: 15_000 })

    const search = page.getByPlaceholder('Ieškoti vardo ar pastabų')
    await search.fill('zara')
    await expect(page.getByRole('button', { name: 'Zara Jones', exact: true })).toBeVisible()

    await search.fill('no_such_person_xyz')
    await expect(page.getByText('Dar nėra asmenų – naudokite Pridėti asmenį')).toBeVisible()
  })

  test('cancel pending link clears the linking banner', async ({ page }) => {
    test.skip(!backendUp, 'Start Postgres + backend on port 8080 (e.g. docker compose up -d from repo root).')

    const login = `e2e_link_${Date.now()}`
    await registerAccount(page, login, 'password123')
    await createTreeAndOpen(page, `Link banner ${login}`)

    await page.getByRole('button', { name: 'Pridėti asmenį' }).click()
    await expect(page.getByRole('button', { name: 'Naujas Asmuo', exact: true })).toBeVisible({ timeout: 15_000 })

    await page.getByRole('button', { name: /Susieti Naujas Asmuo su kitu asmeniu/ }).click()
    await expect(page.getByText(/Susiejama nuo/)).toBeVisible()

    await page.locator('.bg-amber-50').getByRole('button', { name: 'Atšaukti' }).click()
    await expect(page.getByText(/Susiejama nuo/)).not.toBeVisible()
  })
})
