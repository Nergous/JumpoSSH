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
    map: 'Map of the connections',
    mapHint: 'Click a server to go to its pane. Dots run along a line while its terminal receives data.',
    mapEmpty: 'There are no connections. Open a server and it appears here.',
    shared: 'connections: {n}',
    otherWindow: 'in another window',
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
    map: 'Карта подключений',
    mapHint: 'Щёлкните сервер, чтобы перейти к его панели. Точки бегут по линии, пока её терминал получает данные.',
    mapEmpty: 'Подключений нет. Откройте сервер, и он появится здесь.',
    shared: 'соединений: {n}',
    otherWindow: 'в другом окне',
    state: { waiting: 'не достигнут', connecting: 'подключение', connected: 'подключён', failed: 'сбой здесь', lost: 'отключён' },
  },
})
