import { expect, type APIRequestContext, type Page } from '@playwright/test'

const BACKEND_HEALTH = 'http://127.0.0.1:8080/api/health'

export async function readBackendUp(request: APIRequestContext): Promise<boolean> {
  try {
    return (await request.get(BACKEND_HEALTH)).ok()
  } catch {
    return false
  }
}

export async function registerAccount(page: Page, login: string, password: string): Promise<void> {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeVisible()
  await page.getByRole('button', { name: 'Neturite paskyros? Registruotis' }).click()
  await page.getByLabel('Vartotojo vardas').fill(login)
  await page.getByLabel('Slaptažodis (mažiausiai 8 simboliai)', { exact: false }).fill(password)
  await page.getByLabel('Pakartokite slaptažodį').fill(password)
  await page.getByRole('button', { name: 'Registruotis' }).click()
  await expect(page.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).toBeVisible({ timeout: 30_000 })
}

export async function createTreeAndOpen(page: Page, treeName: string): Promise<void> {
  await page.getByPlaceholder('Medžio pavadinimas').fill(treeName)
  await page.getByRole('button', { name: 'Sukurti ir atidaryti' }).click()
  await expect(page.getByRole('button', { name: 'Keisti medį' })).toBeVisible({ timeout: 30_000 })
}

export async function loginAccount(page: Page, login: string, password: string): Promise<void> {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeVisible()
  await page.getByLabel('Vartotojo vardas').fill(login)
  await page.getByLabel('Slaptažodis (mažiausiai 8 simboliai)', { exact: false }).fill(password)
  await page.getByRole('button', { name: 'Prisijungti' }).click()
  await expect(page.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).toBeVisible({ timeout: 30_000 })
}
