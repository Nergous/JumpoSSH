import { describe, expect, it } from 'vitest'
import { messages } from '../i18n/messages'
import { LANGS } from '../i18n/schema'
import type { ServerView } from '../types'
import { HOST_COLORS, distinctColors, hostColorVar, identityOf, isHostColor, stripeBackground } from './hostColors'

const srv = (id: string, color = '', production = false): ServerView => ({
  id, name: id, host: 'h', user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color, production,
})

describe('host colours', () => {
  it('knows its names and nothing else', () => {
    expect(isHostColor('red')).toBe(true)
    for (const x of ['', 'magenta', '#ff0000', 'Red', null, undefined, 3]) expect(isHostColor(x)).toBe(false)
  })

  it('turns a name into a theme token and anything else into nothing', () => {
    expect(hostColorVar('teal')).toBe('var(--host-teal)')
    // A name from a newer version or a damaged file must not reach a style as it is.
    for (const x of ['', 'magenta', 'red; background: url(x)', null, undefined]) expect(hostColorVar(x)).toBeUndefined()
  })

  it('has a name for every colour in every language', () => {
    for (const lang of LANGS) for (const c of HOST_COLORS) expect(messages[lang].identity.colors[c], `${lang} ${c}`).toBeTruthy()
  })
})

describe('identityOf', () => {
  it('takes the mark the list has now, not the one the pane was opened with', () => {
    const opened = srv('a', 'red', false)
    expect(identityOf(opened, [srv('a', 'green', true)])).toEqual({ color: 'green', production: true })
    expect(identityOf(opened, [srv('a')])).toEqual({ color: '', production: false })
  })

  it('keeps the mark of a server that is not in the list', () => {
    expect(identityOf(srv('quick:1', 'blue', true), [srv('a')])).toEqual({ color: 'blue', production: true })
  })

  it('reads a description without the fields (a tab from an older window) as unmarked', () => {
    expect(identityOf({ id: 'x' }, [])).toEqual({ color: '', production: false })
    expect(identityOf({ id: 'x', color: 'magenta', production: 'yes' as unknown as boolean }, [])).toEqual({ color: '', production: false })
  })
})

describe('the stripe of a tab', () => {
  const mark = (color: string) => ({ color: color as '' | 'red', production: false })

  it('lists the colours of the panes once each, in pane order, skipping unmarked panes', () => {
    expect(distinctColors([mark('red'), mark(''), mark('blue'), mark('red')])).toEqual(['red', 'blue'])
  })

  it('is nothing without colours, one colour, or equal parts with hard edges', () => {
    expect(stripeBackground([])).toBeUndefined()
    expect(stripeBackground(['red'])).toBe('var(--host-red)')
    expect(stripeBackground(['red', 'blue'])).toBe('linear-gradient(90deg, var(--host-red) 0% 50%, var(--host-blue) 50% 100%)')
    expect(stripeBackground(['red', 'blue', 'green'])).toBe(
      'linear-gradient(90deg, var(--host-red) 0% 33.33%, var(--host-blue) 33.33% 66.67%, var(--host-green) 66.67% 100%)',
    )
  })
})