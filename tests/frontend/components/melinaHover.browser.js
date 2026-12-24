// Run with a browser automation page displaying the disconnected voice overlay.
async function checkMelinaHover(page) {
  const tools = page.locator('.melina-tools')
  const pin = tools.locator('button').first()
  async function expectVisible(visible) {
    await page.waitForFunction(expected => {
      const style = getComputedStyle(document.querySelector('.melina-tools'))
      return style.opacity === (expected ? '1' : '0') &&
        style.pointerEvents === (expected ? 'auto' : 'none')
    }, visible, { timeout: 1500 })
  }
  await page.locator('.melina-actions').hover()
  await expectVisible(false)
  await page.locator('.melina-art').hover()
  await expectVisible(true)
  // The transparent corner belongs to the window but not to the figure.
  const corner = await page.locator('#melina').boundingBox()
  await page.mouse.move(corner.x + 12, corner.y + 60)
  await expectVisible(false)
  await page.locator('.melina-art').hover()
  await expectVisible(true)
  await pin.click()
  try {
    await page.mouse.move(-5,-5)
    await expectVisible(false)
    await page.keyboard.press('Tab')
    await expectVisible(true)
  } finally {
    await page.locator('.melina-art').hover()
    await pin.click()
  }
  await page.locator('.melina-actions').hover()
  await expectVisible(false)
}
