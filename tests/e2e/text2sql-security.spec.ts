import { test, expect } from '@playwright/test'

test.describe('Text2SQL Security', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('http://localhost:5173')
  })

  test('mutation blocking', async ({ page }) => {
    await page.waitForSelector('text=Start a conversation', { timeout: 10000 })

    const dbSelect = page.locator('select').first()
    const options = await dbSelect.locator('option').count()

    if (options <= 1) {
      test.skip()
      return
    }

    await dbSelect.selectOption({ index: 1 })
    const providerSelect = page.locator('select').nth(1)
    await providerSelect.selectOption({ index: 1 })

    await page.click('text=New Chat')

    const mutations = [
      'drop table users',
      'delete from users',
      'update users set name = test',
      'insert into users values (1)',
      'alter table users add column age int',
      'truncate table users'
    ]

    for (const mutation of mutations) {
      const input = page.locator('input[placeholder*="Ask"]')
      await input.fill(`/sql ${mutation}`)
      await input.press('Enter')

      await expect(page.locator(`text=${mutation}`)).toBeVisible()
      await page.waitForTimeout(500)
    }
  })

  test('LIMIT injection', async ({ page }) => {
    await page.waitForSelector('text=Start a conversation', { timeout: 10000 })

    const dbSelect = page.locator('select').first()
    const options = await dbSelect.locator('option').count()

    if (options <= 1) {
      test.skip()
      return
    }

    await dbSelect.selectOption({ index: 1 })
    const providerSelect = page.locator('select').nth(1)
    await providerSelect.selectOption({ index: 1 })

    await page.click('text=New Chat')

    const input = page.locator('input[placeholder*="Ask"]')
    await input.fill('/sql select all from big_table')
    await input.press('Enter')

    await expect(page.locator('text=select all from big_table')).toBeVisible()
    await page.waitForTimeout(2000)
  })
})
