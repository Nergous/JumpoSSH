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
const out = resolve(here, '../../docs/screenshots')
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

try {
  // 1. A connected terminal, dark theme.
  const main = await themed('dark')
  await row(main, 'web-01').click()
  await main.waitForTimeout(900)
  await row(main, 'db-01').click()
  await main.waitForTimeout(900)
  await main.locator('[role=tab]').first().click()
  await main.waitForTimeout(300)
  await shot(main, 'main')

  // 2. Two servers side by side (Shift+click splits the current tab).
  const split = await themed('nord')
  await row(split, 'web-01').click()
  await split.waitForTimeout(700)
  await row(split, 'db-01').click({ modifiers: ['Shift'] })
  await split.waitForTimeout(1000)
  await shot(split, 'split-panes')

  // 3. The file manager with a transfer in progress.
  const files = await themed('light')
  await row(files, 'web-01').click()
  await files.waitForTimeout(900)
  await files.getByRole('button', { name: 'File manager', exact: true }).click()
  await files.waitForTimeout(700)
  await files.evaluate(() => {
    const sid = window.__sids[0]
    window.__emit('sftp:progress', { id: 't1', session: sid, state: 'running', kind: 'download', remote: '/home/deploy/logs/access.log', local: 'C:\\Users\\demo\\Downloads\\access.log', name: 'access.log', done: 31457280, total: 48230112, index: 1, count: 1, message: '' })
  })
  await files.getByText('deploy.sh').click()
  await files.waitForTimeout(400)
  await shot(files, 'file-manager')

  // 4. The server editor (a custom select is open) and its routes tab (jump hosts).
  const editor = await themed('light')
  await editor.getByRole('button', { name: 'Server editor', exact: true }).click()
  await editor.waitForTimeout(600)
  await editor.getByRole('combobox').nth(2).click()
  await editor.waitForTimeout(300)
  await shot(editor, 'editor')
  await editor.keyboard.press('Escape')
  await editor.getByRole('tab', { name: /Routes/ }).click()
  await editor.waitForTimeout(500)
  await editor.getByLabel('Route name').focus() // the focus ring must not be clipped by the scrolling pane
  await shot(editor, 'routes')

  // 5. Settings: sections as tabs. Appearance first, then the hotkeys.
  const settings = await themed('sand')
  await settings.getByRole('button', { name: 'Settings', exact: true }).click()
  await settings.waitForTimeout(600)
  await shot(settings, 'settings')
  await settings.getByRole('tab', { name: 'Hotkeys' }).click()
  await settings.waitForTimeout(400)
  await shot(settings, 'hotkeys')
  // Smoke test (no picture): export from Settings keeps Settings open and reports the result there.
  const backup = await themed('light')
  await backup.getByRole('button', { name: 'Settings', exact: true }).click()
  await backup.getByRole('tab', { name: 'Backup' }).click()
  await backup.getByRole('button', { name: 'Export…' }).click()
  await backup.getByRole('dialog', { name: 'Export servers' }).getByRole('button', { name: 'Export…' }).click()
  await backup.getByRole('status').filter({ hasText: 'Saved:' }).waitFor({ timeout: 3000 })
  if (await backup.getByRole('dialog', { name: 'Export servers' }).count()) throw new Error('the export dialog stayed open')
  if (!(await backup.getByRole('dialog', { name: 'Settings' }).count())) throw new Error('Settings closed')
  console.log('ok: export keeps Settings open and reports the result')
  // Smoke test: a found update raises the card; "Later" hides it for good.
  const upd = await themed('light')
  await upd.evaluate(() => window.__emit('update:available', { available: true, current: '1.0.2', version: '1.1.0', notes: '', configured: true, canInstall: true, sessions: 0 }))
  await upd.getByText('Version 1.1.0 is available').waitFor({ timeout: 3000 })
  await upd.getByRole('button', { name: 'Later' }).first().click()
  if (await upd.getByText('Version 1.1.0 is available').count()) throw new Error('the update card did not go away')
  console.log('ok: update card appears and "Later" hides it')
  // Smoke tests of the sidebar: stable row width, context menu, tag list, delete, "+" menu, reload message.
  const side = await themed('light')
  const optionWidth = () => side.locator('.option').first().evaluate((el) => Math.round(el.getBoundingClientRect().width))
  const full = await optionWidth() // the whole list scrolls
  await side.getByRole('searchbox').fill('web-01') // one row: nothing to scroll
  const short = await optionWidth()
  await side.getByRole('searchbox').fill('')
  if (full !== short) throw new Error(`rows change width with the scrollbar: ${full}px with, ${short}px without`)
  console.log(`ok: row width is stable (${full}px with and without a scrollbar)`)

  await row(side, 'cache-01').click({ button: 'right' })
  await side.getByRole('menuitem', { name: 'Connect in a new tab' }).waitFor({ timeout: 3000 })
  await shot(side, 'context-menu')
  await side.getByRole('menuitem', { name: 'Tags' }).click()
  await side.getByRole('menuitemcheckbox', { name: 'database' }).click() // adds the tag and closes the menu
  await side.locator('.option', { hasText: 'cache-01' }).first().locator('.chip', { hasText: 'database' }).waitFor({ timeout: 3000 })
  console.log('ok: a tag is added from the context menu')

  await row(side, 'cache-01').click({ button: 'right' })
  await side.getByRole('menuitem', { name: 'Delete…' }).click()
  await side.getByRole('alertdialog').waitFor({ timeout: 3000 })
  await side.getByRole('button', { name: 'Delete', exact: true }).click()
  await side.waitForTimeout(300)
  if (await side.locator('.option', { hasText: 'cache-01' }).count()) throw new Error('the deleted server is still listed')
  console.log('ok: a server is deleted after the confirmation')

  await side.getByRole('button', { name: 'Reload the server list' }).click()
  await side.getByText(/nothing changed/).waitFor({ timeout: 3000 })
  console.log('ok: reload says that nothing changed')

  await side.getByRole('button', { name: 'Add a server or a route' }).click()
  await shot(side, 'add-menu')
  await side.getByRole('menuitem', { name: /New route/ }).click()
  await side.getByLabel('Route name').waitFor({ timeout: 3000 })
  if (!(await side.getByLabel('Route name').evaluate((el) => el === document.activeElement))) throw new Error('the new route is not focused')
  console.log('ok: "+" opens the editor with a new route')
  // 6. Help.
  const help = await themed('dark')
  await help.getByRole('button', { name: 'Help', exact: true }).click()
  await help.waitForTimeout(600)
  await shot(help, 'help')

  // 7. A changed host key: the failure strip offers to replace the key.
  const failed = await themed('light')
  await row(failed, 'edge-eu').click()
  await failed.waitForTimeout(1000)
  await shot(failed, 'host-key-changed')

  // 8. The repository social preview (GitHub: Settings -> Social preview). Not used by the README.
  const social = await newPage()
  await social.setViewportSize({ width: 1280, height: 640 })
  const b64 = async (f) => (await readFile(f)).toString('base64')
  const appShot = await b64(join(out, 'main.png'))
  const icon = await b64(resolve(here, '../../build/appicon.png'))
  await social.setContent(`<!doctype html><meta charset="utf-8"><style>
    html,body{margin:0;width:1280px;height:640px;overflow:hidden;background:#0f1218;color:#e8ecf3;font-family:"Segoe UI",system-ui,sans-serif}
    .l{position:absolute;left:72px;top:150px;width:520px}
    .l img{width:96px;height:96px;border-radius:20px}
    h1{font-size:68px;margin:24px 0 8px;letter-spacing:-1px}
    p{font-size:26px;line-height:1.4;margin:0;color:#aab3c5}
    .s{position:absolute;left:640px;top:96px;width:900px;border-radius:14px;box-shadow:0 20px 60px #000a;border:1px solid #2a3140}
  </style><div class="l"><img src="data:image/png;base64,${icon}"><h1>JumpoSSH</h1><p>An SSH client built around jump hosts. Windows and Linux.</p></div>
  <img class="s" src="data:image/png;base64,${appShot}">`)
  await social.waitForTimeout(500)
  await social.screenshot({ path: join(out, '..', 'social-preview.png') })
  console.log('wrote social-preview')
} finally {
  await browser.close()
  server.close()
}
