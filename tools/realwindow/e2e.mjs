// End-to-end check against the REAL window (see probe.mjs). Needs tools/testsshd running (ports 2200/2201).
import { createRequire } from 'node:module'
import { fileURLToPath } from 'node:url'
const require = createRequire(new URL('../screenshots/', import.meta.url))
const { chromium } = require('playwright-core')
const out = (n) => fileURLToPath(new URL(`./${n}.png`, import.meta.url))

const browser = await chromium.connectOverCDP(`http://127.0.0.1:${process.argv[2] || '9333'}`)
const page = browser.contexts()[0].pages()[0]
const errors = []
page.on('pageerror', (e) => errors.push(e.message))
const ok = (m) => console.log('ok:', m)
const fail = (m) => { console.log('FAIL:', m); process.exitCode = 1 }

// 1. A Go call with a struct in and out: save two servers (direct and through a jump host).
const saved = await page.evaluate(async () => {
  const { Call } = await import('/wails/runtime.js')
  const A = 'jumpossh/internal/app.App.'
  const cfg = await Call.ByName(A + 'EditableConfig')
  const ep = (id, host, port, user, pass) => ({ id, host, port, user, auth: 'password', keyPath: '', hasPassword: false, password: pass, passwordAction: 'set' })
  cfg.routes = [{ id: 'r1', name: 'jump', hops: [ep('h1', '127.0.0.1', 2201, 'ju', 'jpass')] }]
  cfg.servers = [
    { ...ep('s1', '127.0.0.1', 2200, 'tu', 'tpass'), name: 'direct', group: '', tags: ['t'], favorite: false, route: 'direct' },
    { ...ep('s2', '127.0.0.1', 2200, 'tu', 'tpass'), name: 'viajump', group: '', tags: [], favorite: true, route: 'r1' },
  ]
  await Call.ByName(A + 'SaveConfig', cfg)
  return (await Call.ByName(A + 'Servers')).servers.map((s) => s.name)
})
saved.join() === 'direct,viajump' || saved.join() === 'viajump,direct' ? ok(`SaveConfig/Servers round trip: ${saved}`) : fail(`servers: ${saved}`)
// 3. Clipboard, window controls, external-link plumbing do not throw.
const misc = await page.evaluate(async () => {
  const { Clipboard, Window } = await import('/wails/runtime.js')
  await Clipboard.SetText('jumpossh-clip')
  return { clip: await Clipboard.Text(), maximised: await Window.IsMaximised() }
})
misc.clip === 'jumpossh-clip' ? ok('clipboard round trip') : fail('clipboard: ' + JSON.stringify(misc))
await page.getByRole('button', { name: /Maximi|Развернуть/i }).first().click().catch(() => {})
await page.waitForTimeout(500)
const max = await page.evaluate(async () => (await (await import('/wails/runtime.js')).Window.IsMaximised()))
max ? ok('title bar maximise works') : fail('window did not maximise')
await page.screenshot({ path: out('maximised') })
await page.evaluate(async () => (await import('/wails/runtime.js')).Window.Restore())


// Importing /wails/runtime.js a second time replaces the page's event dispatcher: reload before the sessions.
await page.reload()
await page.getByText('direct').first().waitFor({ timeout: 5000 })
// After a reload the program offers to restore the tabs of the previous run: start clean.
await page.getByRole('button', { name: /Начать с нуля|Start fresh|Start from scratch/i }).click({ timeout: 2500 }).catch(() => {})

// xterm draws on a canvas (WebGL), so the output is read from the events the page receives: the
// framework's dispatcher is wrapped to keep a copy of the terminal data.
await page.evaluate(() => {
  window.__termText = ''
  const orig = window._wails.dispatchWailsEvent
  window._wails.dispatchWailsEvent = (ev) => {
    if (ev.name === 'term:data') window.__termText += new TextDecoder().decode(Uint8Array.from(atob(ev.data.data), (c) => c.charCodeAt(0)))
    return orig(ev)
  }
})
// 2. Connect: a host-key question (Go -> prompt event -> dialog -> AnswerPrompt) and terminal data events.
async function connectAndEcho(name, word) {
  await page.locator('.option', { hasText: name }).first().click()
  const trust = page.getByRole('button', { name: /^(Yes|Да|Доверять|Trust|Accept|Принять)/i }).first()
  await trust.waitFor({ timeout: 8000 }).then(() => trust.click(), () => {})
  await page.locator('.xterm').last().waitFor({ timeout: 8000 })
  await page.waitForTimeout(1200)
  await page.keyboard.type(word + '\n')
  await page.waitForFunction((w) => window.__termText.includes('you typed: ' + w), word, { timeout: 8000 })
}
try { await connectAndEcho('direct', 'echo-direct'); ok('direct session: keys reach Go and terminal output comes back as events') } catch (e) { fail('direct session: ' + e.message.split('\n')[0]); await page.screenshot({ path: out('fail-direct') }) }
await page.screenshot({ path: out('connected') })
try { await connectAndEcho('viajump', 'echo-jump'); ok('session through a jump host') } catch (e) { fail('jump session: ' + e.message.split('\n')[0]); await page.screenshot({ path: out('fail-jump') }) }

if (errors.length) fail('page errors: ' + errors.join(' | '))
await browser.close()
