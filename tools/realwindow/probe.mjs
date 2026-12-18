// Drives the REAL application window (WebView2) over the debugging port that a sandboxed run opens
// (JUMPOSSH_SANDBOX + JUMPOSSH_DEBUG_PORT). Usage: node probe.mjs [port]
import { createRequire } from 'node:module'
const require = createRequire(new URL('../screenshots/', import.meta.url))
const { chromium } = require('playwright-core')

const port = process.argv[2] || '9333'
const browser = await chromium.connectOverCDP(`http://127.0.0.1:${port}`)
const page = browser.contexts()[0].pages()[0]
page.on('pageerror', (e) => console.log('PAGE ERROR:', e.message))
page.on('console', (m) => { if (m.type() === 'error') console.log('console error:', m.text()) })
console.log('url:', page.url(), '| title:', await page.title())
await page.waitForTimeout(1000)
console.log('body text:', (await page.locator('body').innerText()).replace(/\s+/g, ' ').slice(0, 200))
await page.screenshot({ path: new URL('./real.png', import.meta.url).pathname.replace(/^\/([A-Z]:)/, '$1') })
await browser.close()
