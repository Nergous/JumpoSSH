// Moves a live SSH tab into a window of its own and back, against the REAL window (see probe.mjs). Needs tools/testsshd
// (port 2200) and a freshly started app (start.ps1). Uses only the debugging protocol.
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

// --- out ---
const popOut = main.getByRole('button', { name: /новом окне|new window/i })
const opened = ctx.waitForEvent('page', { timeout: 15000 })
await popOut.click()
let extra
try { extra = await opened } catch { fail('no second window appeared'); process.exit(1) }
extra.on('pageerror', (e) => errors.push('extra: ' + e.message))
await extra.waitForLoadState('domcontentloaded')
await extra.locator('.xterm').first().waitFor({ timeout: 10000 })
ok('a window opened: ' + extra.url())
await wait(800)
await capture(extra)
await extra.keyboard.type('after-move\n')
try { await echoes(extra, 'after-move'); ok('the session goes on in the new window (keys in, output back)') } catch (e) { fail('new window: ' + e.message.split('\n')[0]) }
await extra.screenshot({ path: out('extra') })
const mainTabs = await main.locator('[role=tab]').count()
mainTabs === 0 ? ok('the tab left the main window') : fail('main still has ' + mainTabs + ' tab(s)')
await main.screenshot({ path: out('main-after-out') })

// --- close request of the extra window asks first ---
await extra.getByRole('button', { name: /^(Close|Закрыть)$/ }).first().click()
const stay = extra.getByRole('button', { name: /^(Stay|Остаться)$/ })
try { await stay.waitFor({ timeout: 4000 }); ok('closing the window asks first'); await stay.click() } catch { fail('no question when closing a window with a live connection') }

// --- back ---
const popIn = extra.getByRole('button', { name: /Вернуть вкладку|Return this tab/i })
await popIn.click()
await main.locator('[role=tab]').first().waitFor({ timeout: 10000 }).then(() => ok('the tab is back in the main window'), () => fail('the tab did not come back'))
await wait(1000)
await capture(main)
await main.keyboard.type('back-home\n')
try { await echoes(main, 'back-home'); ok('the session goes on after coming back') } catch (e) { fail('after return: ' + e.message.split('\n')[0]) }
await main.screenshot({ path: out('main-after-back') })
await wait(1500)
ctx.pages().length === 1 ? ok('the extra window closed itself') : fail('windows left: ' + ctx.pages().length)

if (errors.length) fail('page errors: ' + errors.join(' | '))
await browser.close()
