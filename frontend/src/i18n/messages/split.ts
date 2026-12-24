// Texts of splitting a tab with another server: the picker of the tab bar and dragging a server onto a pane.
import { defineMessages } from '../schema'

export const split = defineMessages({
  en: {
    pick: 'Split with another server',
    title: 'New pane',
    direction: 'Where the new pane goes',
    right: 'To the right',
    down: 'Below',
    search: 'Search servers',
    list: 'Servers',
    same: 'Same server',
    none: 'No server matches',
    more: 'And {n} more: narrow the search',
    full: 'This tab already has {max} panes',
    dropHere: 'Open {name} here',
    dragHint: 'Drag onto a pane to split it there',
    menuSame: 'Same server',
    menuOther: 'Another server…',
  },
  ru: {
    pick: 'Разделить с другим сервером',
    title: 'Новая панель',
    direction: 'Где появится новая панель',
    right: 'Справа',
    down: 'Снизу',
    search: 'Поиск серверов',
    list: 'Серверы',
    same: 'Тот же сервер',
    none: 'Подходящих серверов нет',
    more: 'И ещё {n}: уточните поиск',
    full: 'На этой вкладке уже {max} панели',
    dropHere: 'Открыть {name} здесь',
    dragHint: 'Перетащите на панель, чтобы разделить её там',
    menuSame: 'Тот же сервер',
    menuOther: 'Другой сервер…',
  },
})