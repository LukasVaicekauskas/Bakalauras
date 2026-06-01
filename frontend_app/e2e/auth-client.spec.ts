import { expect, test } from '@playwright/test'

test.describe('auth form (client-side, no API)', () => {
  test('register rejects mismatched passwords before calling the server', async ({ page }) => {
    await page.goto('/')
    await expect(page.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeVisible({
      timeout: 30_000,
    })
    await page.getByRole('button', { name: 'Neturite paskyros? Registruotis' }).click()
    await page.getByLabel('Vartotojo vardas').fill(`pw_mismatch_${Date.now()}`)
    await page.getByLabel('Slaptažodis (mažiausiai 8 simboliai)', { exact: false }).fill('password123')
    await page.getByLabel('Pakartokite slaptažodį').fill('password999')
    await page.getByRole('button', { name: 'Registruotis' }).click()
    await expect(page.getByText('Slaptažodžiai nesutampa.')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).not.toBeVisible()
  })
})
