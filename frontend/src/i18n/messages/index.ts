// All texts of the interface, by language. A new group of texts is a file in this folder (see ../schema.ts)
// and one line in `build` below, which says under what key the group is mounted.
import { LANGS, type Lang } from '../schema'
import { app } from './app'
import { appearance } from './appearance'
import { broadcast } from './broadcast'
import { editor } from './editor'
import { extra } from './extra'
import { help } from './help'
import { identity } from './identity'
import { keys } from './keys'
import { sftp } from './sftp'
import { macros } from './macros'
import { fun } from './fun'
import { monitor } from './monitor'
import { routes } from './routes'
import { snippets } from './snippets'
import { tunnels } from './tunnels'
import { split } from './split'
import { term } from './term'

function build(lang: Lang) {
  return {
    ...app[lang], // its groups sit at the root: `sidebar.title`
    editor: editor[lang],
    sftp: sftp[lang],
    termx: term[lang],
    extra: extra[lang],
    keys: keys[lang],
    help: help[lang],
    identity: identity[lang],
    broadcast: broadcast[lang],
    macros: macros[lang],
    monitor: monitor[lang],
    appearance: appearance[lang],
    fun: fun[lang],
    routes: routes[lang],
    snippets: snippets[lang],
    tunnels: tunnels[lang],
    split: split[lang],
  }
}

/** The shape of the texts of one language. */
export type Messages = ReturnType<typeof build>

export const messages = Object.fromEntries(LANGS.map((lang) => [lang, build(lang)])) as Record<Lang, Messages>
