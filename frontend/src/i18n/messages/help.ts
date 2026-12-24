// Labels of the help dialog (`help.<...>`). The help text itself is data: see i18n/help/.
// vue-i18n treats { } @ | $ as syntax: never write them outside of {param} placeholders (pass such text as a parameter).
import { defineMessages } from '../schema'

export const help = defineMessages({
  en: {
    title: 'Help',
    open: 'Help',
    contents: 'Help topics',
    close: 'Close',
    hotkeyAction: 'Action',
    hotkeyCurrent: 'Hotkey',
    hotkeyDefault: 'Default',
  },
  ru: {
    title: 'Справка',
    open: 'Справка',
    contents: 'Разделы справки',
    close: 'Закрыть',
    hotkeyAction: 'Действие',
    hotkeyCurrent: 'Клавиши',
    hotkeyDefault: 'По умолчанию',
  },
})
