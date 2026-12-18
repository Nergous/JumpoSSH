// Drags a live SSH tab out of the tab bar into a window of its own and drops it on the main window again, with
// pointer events sent through the debugging protocol (never the desktop mouse). Needs tools/testsshd (port 2200) and a fresh app.
import { createRequire } from 'node:module'
import { fileURLToPath } from 'node:url'
const require = createRequire(new URL('../screenshots/', import.meta.url))
const { chromium } = require('playwright-core')
const out = (n) => fileURLToPath(new URL(`./${n}.png`, import.meta.url))

const browser = await chromium.connectOverCDP(`http://127.0.0.1:${process.argv[2] || '9333'}`)
const ctx = browser.contexts()[0]
const main = ctx.pages()[0]
const errors = []
main.on('pageerror', (e) => errors.push('main: ' + e.message))
const ok = (m) => console.log('ok:', m)
const fail = (m) => { console.log('FAIL:', m); process.exitCode = 1 }
const wait = (ms) => new Promise((r) => setTimeout(r, ms))
const A = 'jumpossh/internal/app.App.'

await main.evaluate(async (A) => {
  const { Call } = await import('/wails/runtime.js')
  const cfg = await Call.ByName(A + 'EditableConfig')
  cfg.routes = []
  cfg.servers = [{ id: 's1', host: '127.0.0.1', port: 2200, user: 'tu', auth: 'password', keyPath: '', hasPassword: false, password: 'tpass', passwordAction: 'set', name: 'direct', group: '', tags: [], favorite: false, route: 'direct' }]
  await Call.ByName(A + 'SaveConfig', cfg)
}, A)
await main.reload() // a second import of the runtime replaces the event dispatcher
await main.getByText('direct').first().waitFor({ timeout: 5000 })
await main.getByRole('button', { name: /Начать с нуля|Start fresh|Start from scratch/i }).click({ timeout: 2500 }).catch(() => {})

// xterm draws on a canvas, so the output is read from the events the page receives.
const capture = (page) => page.evaluate(() => {
  window.__termText = ''
  const orig = window._wails.dispatchWailsEvent
  window._wails.dispatchWailsEvent = (ev) => {
    if (ev.name === 'term:data') window.__termText += new TextDecoder().decode(Uint8Array.from(atob(ev.data.data), (c) => c.charCodeAt(0)))
    return orig(ev)
  }
})
const echoes = (page, word) => page.waitForFunction((w) => window.__termText.includes('you typed: ' + w), word, { timeout: 8000 })
await capture(main)

await main.locator('.option', { hasText: 'direct' }).first().click()
const trust = main.getByRole('button', { name: /^(Yes|Да|Доверять|Trust|Accept|Принять)/i }).first()
await trust.waitFor({ timeout: 8000 }).then(() => trust.click(), () => {})
await main.locator('.xterm').last().waitFor({ timeout: 8000 })
await wait(1200)
await main.keyboard.type('before-move\n')
await echoes(main, 'before-move')
ok('connected in the main window')

// --- drag out of the bar ---
const geometry = (page) => page.evaluate(() => ({ x: window.screenX, y: window.screenY, w: window.outerWidth, h: window.outerHeight }))
const mainGeo = await geometry(main)
console.log('main window at', JSON.stringify(mainGeo))
const box = await main.locator('[role=tab]').first().boundingBox()
const startX = box.x + 30, startY = box.y + box.height / 2
const dropX = box.x + 60, dropY = 330 // well below the bar: the tab is torn out and dropped in the middle of the window
const opened = ctx.waitForEvent('page', { timeout: 15000 })
await main.mouse.move(startX, startY)
await main.mouse.down()
for (let i = 1; i <= 12; i++) await main.mouse.move(startX + ((dropX - startX) * i) / 12, startY + ((dropY - startY) * i) / 12)
const ghost = await main.locator('.ghost.torn').count()
ghost === 1 ? ok('the dragged tab shows the tear-off hint') : fail('no tear-off hint while dragging (' + ghost + ')')
await main.mouse.up()
let extra
try { extra = await opened } catch { fail('dropping the tab outside the bar opened no window'); process.exit(1) }
extra.on('pageerror', (e) => errors.push('extra: ' + e.message))
await extra.locator('.xterm').first().waitFor({ timeout: 10000 })
const extraGeo = await geometry(extra)
console.log('extra window at', JSON.stringify(extraGeo), 'pointer was at screen', mainGeo.x + dropX, mainGeo.y + dropY)
ok('a window opened where the tab was dropped')
await wait(800)
await capture(extra)
await extra.keyboard.type('dragged\n')
try { await echoes(extra, 'dragged'); ok('the session goes on in the dragged-out window') } catch (e) { fail('dragged window: ' + e.message.split('\n')[0]) }
;(await main.locator('[role=tab]').count()) === 0 ? ok('the tab left the main window') : fail('main still has the tab')

// --- drop it back onto the main window ---
const ebox = await extra.locator('[role=tab]').first().boundingBox()
const sx = ebox.x + 30, sy = ebox.y + ebox.height / 2
const tx = 300, ty = 330 // a point of the extra window that lies over the main window as well
console.log('dropping at screen', extraGeo.x + tx, extraGeo.y + ty, 'main covers', mainGeo.x, mainGeo.y, mainGeo.x + mainGeo.w, mainGeo.y + mainGeo.h)
await extra.mouse.move(sx, sy)
await extra.mouse.down()
for (let i = 1; i <= 12; i++) await extra.mouse.move(sx + ((tx - sx) * i) / 12, sy + ((ty - sy) * i) / 12)
await extra.mouse.up()
await main.locator('[role=tab]').first().waitFor({ timeout: 10000 }).then(() => ok('the tab joined the main window when dropped on it'), () => fail('the tab did not join the main window'))
await wait(1500)
ctx.pages().length === 1 ? ok('the emptied window closed itself') : fail('windows left: ' + ctx.pages().length)
await capture(main)
await main.keyboard.type('home-again\n')
try { await echoes(main, 'home-again'); ok('the session goes on in the main window') } catch (e) { fail('main after drop: ' + e.message.split('\n')[0]) }

if (errors.length) fail('page errors: ' + errors.join(' | '))
await browser.close()