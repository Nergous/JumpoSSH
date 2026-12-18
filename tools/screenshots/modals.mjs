// Renders the README screenshots: serves frontend/dist, injects the demo bridge (bridge.js) and
// drives the real UI in a headless Chromium-based browser.
//
//   cd frontend && npm run build           (once, or after UI changes)
//   cd tools/screenshots && npm install && node shoot.mjs
//
// Set BROWSER_PATH to a Chrome/Edge executable if none is found automatically.
import { chromium } from 'playwright-core'
import { createServer } from 'node:http'
import { existsSync } from 'node:fs'
import { mkdir, readFile } from 'node:fs/promises'
import { dirname, extname, join, normalize, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const dist = resolve(here, '../../frontend/dist')
const out = resolve(here, '../../dist-dev/modals')
const types = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.png': 'image/png', '.svg': 'image/svg+xml', '.woff2': 'font/woff2', '.json': 'application/json' }

const candidates = [
  process.env.BROWSER_PATH,
  'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe',
  'C:\\Program Files\\Microsoft\\Edge\\Application\\msedge.exe',
  'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe',
  '/usr/bin/google-chrome',
  '/usr/bin/chromium',
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
].filter(Boolean)
const executablePath = candidates.find((p) => existsSync(p))
if (!executablePath) throw new Error('No Chrome/Edge found: set BROWSER_PATH')
if (!existsSync(join(dist, 'index.html'))) throw new Error('frontend/dist is missing: run "npm run build" in frontend/')

const server = createServer(async (req, res) => {
  const rel = normalize(decodeURIComponent(new URL(req.url, 'http://x').pathname)).replace(/^([/\\])+/, '')
  const file = join(dist, rel === '' ? 'index.html' : rel)
  if (!file.startsWith(dist)) return res.writeHead(403).end()
  try {
    const body = await readFile(file)
    res.writeHead(200, { 'content-type': types[extname(file)] || 'application/octet-stream' }).end(body)
  } catch {
    res.writeHead(404).end()
  }
})
await new Promise((ok) => server.listen(0, '127.0.0.1', ok))
const url = `http://127.0.0.1:${server.address().port}/`

await mkdir(out, { recursive: true })
const browser = await chromium.launch({ executablePath, headless: true })
// Every scene gets its own context: its own localStorage, so no saved layout leaks between scenes.
async function newPage() {
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, locale: 'en-US', deviceScaleFactor: 1 })
  await context.addInitScript({ path: join(here, 'bridge.js') })
  return context.newPage()
}

const shot = async (page, name) => {
  await page.screenshot({ path: join(out, `${name}.png`) })
  console.log('wrote', name)
}

const theme = (name) => (page) => page.evaluate((n) => localStorage.setItem('jumpossh.theme', n), name)
// The theme is read when the bundle loads, so set it and reload.
async function themed(name, extra) {
  const page = await newPage()
  page.on('pageerror', (e) => console.error('page error:', e.message))
  await page.goto(url)
  await theme(name)(page)
  await page.reload()
  await page.getByText('web-01').first().waitFor()
  if (extra) await extra(page)
  return page
}
const row = (page, name) => page.locator('.option', { hasText: name }).first()

const ok = (m) => console.log('ok:', m)
const bad = (m) => { console.log('FAIL:', m); process.exitCode = 1 }
const rect = (page, sel) => page.locator(sel).first().evaluate((e) => { const r = e.getBoundingClientRect(); return { x: r.x, y: r.y, w: r.width, h: r.height } })
try {
  const page = await themed('dark')
  const openSettings = () => page.getByRole('button', { name: 'Settings', exact: true }).first().click()

  // 1. Opens with an animation, closes with the cross, with a click outside, with Escape.
  await openSettings()
  await page.locator('.panel').waitFor()
  const early = await page.locator('.panel').evaluate((e) => getComputedStyle(e).opacity)
  Number(early) < 1 ? ok('the dialog fades in (opacity ' + Number(early).toFixed(2) + ' right after it appeared)') : bad('no enter animation: opacity ' + early)
  await page.waitForTimeout(400)
  await page.locator('.panel .close').click()
  await page.waitForTimeout(40)
  ;(await page.locator('.scrim').count()) === 1 ? ok('the dialog is still there while it fades out') : bad('no leave animation')
  await page.locator('.scrim').waitFor({ state: 'detached', timeout: 2000 }).then(() => ok('the cross closes it'), () => bad('the cross did not close the dialog'))

  await openSettings(); await page.waitForTimeout(400)
  await page.mouse.click(30, 400)
  await page.locator('.scrim').waitFor({ state: 'detached', timeout: 2000 }).then(() => ok('a click outside closes it'), () => bad('outside click did not close'))

  // 2. Resize: right edge, bottom-right corner, the content follows, the size is remembered, double click resets.
  await openSettings(); await page.waitForTimeout(400)
  const r0 = await rect(page, '.panel')
  const right = { x: r0.x + r0.w - 1, y: r0.y + r0.h / 2 }
  await page.mouse.move(right.x, right.y); await page.mouse.down(); await page.mouse.move(right.x + 60, right.y, { steps: 6 }); await page.mouse.up()
  const r1 = await rect(page, '.panel')
  Math.abs(r1.w - (r0.w + 120)) <= 2 && Math.abs(r1.h - r0.h) <= 1 ? ok(`right edge: width ${r0.w} -> ${r1.w}`) : bad(`right edge: ${JSON.stringify(r0)} -> ${JSON.stringify(r1)}`)
  const corner = { x: r1.x + r1.w - 2, y: r1.y + r1.h - 2 }
  await page.mouse.move(corner.x, corner.y); await page.mouse.down(); await page.mouse.move(corner.x + 20, corner.y + 90, { steps: 6 }); await page.mouse.up()
  const r2 = await rect(page, '.panel')
  r2.h > r1.h + 150 ? ok(`corner: height ${r1.h} -> ${r2.h}`) : bad(`corner did not grow the height: ${JSON.stringify(r2)}`)
  const content = await rect(page, '.content')
  const body = await rect(page, '.body')
  content.h > 460 && content.y + content.h <= body.y + body.h + 1 ? ok('the content grew with the dialog (' + Math.round(content.h) + ' px)') : bad(`content ${JSON.stringify(content)} body ${JSON.stringify(body)}`)
  await shot(page, 'settings-resized')
  await page.mouse.click(30, 400) // an outside click closes
  await page.locator('.scrim').waitFor({ state: 'detached' })
  await openSettings(); await page.waitForTimeout(400)
  const r3 = await rect(page, '.panel')
  Math.abs(r3.w - r2.w) <= 1 && Math.abs(r3.h - r2.h) <= 1 ? ok('the size is remembered') : bad(`not remembered: ${JSON.stringify(r2)} vs ${JSON.stringify(r3)}`)
  const g = await page.locator('.grip.e').boundingBox()
  await page.mouse.dblclick(g.x + g.width / 2, g.y + g.height / 2)
  const r4 = await rect(page, '.panel')
  Math.abs(r4.w - r0.w) <= 1 && Math.abs(r4.h - r0.h) <= 1 ? ok('a double click on an edge restores the own size') : bad(`reset: ${JSON.stringify(r0)} vs ${JSON.stringify(r4)}`)

  // 3. Smallest size and largest size stay inside the window.
  const e = await page.locator('.grip.w').boundingBox()
  await page.mouse.move(e.x + 2, e.y + e.height / 2); await page.mouse.down(); await page.mouse.move(e.x + 900, e.y + e.height / 2, { steps: 8 }); await page.mouse.up()
  ;(await rect(page, '.panel')).w >= 319 ? ok('it does not shrink below the minimum') : bad('shrank too much')
  await page.keyboard.press('Escape')

  // 4. Dragging inside (selecting text) and releasing outside must not close it.
  await openSettings(); await page.waitForTimeout(400)
  const t = await rect(page, '.panel h2')
  await page.mouse.move(t.x + 5, t.y + 5); await page.mouse.down(); await page.mouse.move(20, 400, { steps: 5 }); await page.mouse.up()
  ;(await page.locator('.scrim').count()) === 1 ? ok('releasing the pointer outside after pressing inside does not close it') : bad('closed by a drag that started inside')
  await page.keyboard.press('Escape')

  // 4b. The other big dialogs fill the panel when it is resized.
  for (const [label, open, fill, tag] of [
    ['help', () => page.getByRole('button', { name: /^Help/ }).first().click(), '.help', 'help'],
    ['server editor', () => page.getByRole('button', { name: 'Server editor', exact: true }).click(), '.editor', 'editor'],
  ]) {
    await open(); await page.waitForTimeout(500)
    const a = await rect(page, '.panel')
    const c = { x: a.x + a.w - 2, y: a.y + a.h - 2 }
    await page.mouse.move(c.x, c.y); await page.mouse.down(); await page.mouse.move(c.x - 30, c.y - 100, { steps: 6 }); await page.mouse.up()
    const b = await rect(page, '.panel')
    const inner = await rect(page, fill)
    const bodyBox = await rect(page, '.panel .body')
    b.h < a.h - 150 && inner.h <= bodyBox.h + 1 && inner.h > 150 ? ok(`${label}: smaller dialog, content ${Math.round(inner.h)} px fits the body ${Math.round(bodyBox.h)} px`) : bad(`${label}: ${JSON.stringify({ a, b, inner, bodyBox })}`)
    await shot(page, 'small-' + tag)
    const d = await rect(page, '.panel')
    const g2 = { x: d.x + d.w - 2, y: d.y + d.h - 2 }
    await page.mouse.move(g2.x, g2.y); await page.mouse.down(); await page.mouse.move(g2.x + 400, g2.y + 400, { steps: 6 }); await page.mouse.up()
    const big = await rect(page, '.panel'); const inner2 = await rect(page, fill); const body2 = await rect(page, '.panel .body')
    big.h > b.h + 100 && inner2.h <= body2.h + 1 ? ok(`${label}: bigger dialog, content fills it (${Math.round(inner2.h)} of ${Math.round(body2.h)} px)`) : bad(`${label} big: ${JSON.stringify({ big, inner2, body2 })}`)
    await page.keyboard.press('Escape'); await page.locator('.scrim:not(.ghost)').waitFor({ state: 'detached' })
  }
  // 5. A question: the quit/close confirmation.
  await row(page, 'web-01').click()
  await page.locator('.xterm').first().waitFor()
  await page.waitForTimeout(800)
  await page.getByRole('button', { name: /^Close:/ }).first().click()
  await page.getByRole('alertdialog').waitFor()
  await shot(page, 'close-tab')
  ok('a question opens as an alert dialog')
  await page.mouse.click(30, 400)
  await page.getByRole('alertdialog').waitFor({ state: 'detached', timeout: 2000 }).then(() => ok('a click outside answers it with the safe choice'), () => bad('the question stayed'))
  ;(await page.locator('.tab').count()) === 1 ? ok('and the tab is still open') : bad('the tab was closed by an outside click')
  await page.close()
} catch (e) {
  console.error(e)
  process.exitCode = 1
} finally {
  await browser.close()
  server.close()
}