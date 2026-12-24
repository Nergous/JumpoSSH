// Texts of the route of a connection (`routes.<...>`).
// vue-i18n treats { } @ | $ as syntax: never write them outside of {param} placeholders (pass such text as a parameter).
import { defineMessages } from '../schema'

export const routes = defineMessages({
  en: {
    button: 'Route and latency',
    of: 'Route to {name}',
    graph: 'Route of the connection',
    here: 'This computer',
    ms: '{n} ms',
    total: 'Round trip to the server: {n} ms',
    unknown: 'Nothing is known about this connection yet.',
    state: { waiting: 'not reached', connecting: 'connecting', connected: 'connected', failed: 'failed here', lost: 'disconnected' },
  },
  ru: {
    button: 'Маршрут и задержка',
    of: 'Маршрут до {name}',
    graph: 'Маршрут соединения',
    here: 'Этот компьютер',
    ms: '{n} мс',
    total: 'До сервера и обратно: {n} мс',
    unknown: 'Об этом соединении пока ничего не известно.',
    state: { waiting: 'не достигнут', connecting: 'подключение', connected: 'подключён', failed: 'сбой здесь', lost: 'отключён' },
  },
})
