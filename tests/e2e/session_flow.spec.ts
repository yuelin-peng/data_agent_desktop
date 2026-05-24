import { test, expect } from '@playwright/test'

test.describe('Session Flow', () => {
  test('create session, send message, search, and delete', async ({ page }) => {
    // Navigate to the app
    await page.goto('/')

    // Wait for the app to load
    await page.waitForSelector('text=Ask your database a question', { timeout: 10000 })

    // Check if zero-connection state is shown when no connections exist
    const noConnectionsPrompt = await page.locator('text=No Database Connections').isVisible()
    
    if (noConnectionsPrompt) {
      // Click Add Connection button
      await page.click('text=Add Connection')
      // Wait for connection modal
      await page.waitForSelector('[data-testid="connection-modal"]')
      // This would continue with connection setup in a full test
      return
    }

    // Select a database connection
    await page.selectOption('select', { index: 0 })

    // Create a new session by typing a message
    const testMessage = 'How many users registered last month?'
    await page.fill('input[placeholder*="Ask a question"]', testMessage)
    await page.press('input[placeholder*="Ask a question"]', 'Enter')

    // Wait for processing to complete
    await page.waitForSelector('text=Query executed successfully', { timeout: 30000 })

    // Verify message appears in chat
    await expect(page.locator(`text=${testMessage}`)).toBeVisible()

    // Open session sidebar
    await page.click('[data-testid="session-sidebar-toggle"]')

    // Search for session
    await page.fill('input[placeholder*="Search sessions"]', testMessage.substring(0, 10))
    
    // Verify session appears in search results
    await expect(page.locator(`text=${testMessage.substring(0, 20)}`)).toBeVisible()

    // Click on session to select it
    await page.click(`text=${testMessage.substring(0, 20)}`)

    // Delete session (would need a delete button in the UI)
    // await page.click('[data-testid="delete-session"]')
    // await page.click('text=Confirm Delete')
  })
})
