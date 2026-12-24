// Terminal extras: search, links, font size, rendering. Mounted as `termx` (`termx.<...>`);
// the texts of a terminal session live under `term` in app.ts.
// vue-i18n treats { } @ | $ as syntax: never write them outside of {param} placeholders (pass such text as a parameter).
import { defineMessages } from '../schema'

export const term = defineMessages({
  en: {
    search: {
      label: 'Search in terminal',
      placeholder: 'Find',
      next: 'Next match',
      prev: 'Previous match',
      close: 'Close search',
      matchCase: 'Match case',
      regex: 'Regular expression',
      none: 'No matches',
      invalid: 'Invalid expression',
      count: '{index} of {count}',
      many: 'Many matches',
    },
    settings: {
      title: 'Terminal',
      fontSize: 'Font size',
      fontSmaller: 'Smaller font',
      fontLarger: 'Larger font',
      hardware: 'Hardware rendering',
      hardwareHint: 'Draws the terminal with the graphics card (WebGL): faster scrolling and output. Turn it off if the text looks broken. Links open with Ctrl+click.',
    },
  },
  ru: {
    search: {
      label: 'Поиск в терминале',
      placeholder: 'Найти',
      next: 'Следующее совпадение',
      prev: 'Предыдущее совпадение',
      close: 'Закрыть поиск',
      matchCase: 'Учитывать регистр',
      regex: 'Регулярное выражение',
      none: 'Совпадений нет',
      invalid: 'Некорректное выражение',
      count: '{index} из {count}',
      many: 'Много совпадений',
    },
    settings: {
      title: 'Терминал',
      fontSize: 'Размер шрифта',
      fontSmaller: 'Уменьшить шрифт',
      fontLarger: 'Увеличить шрифт',
      hardware: 'Аппаратная отрисовка',
      hardwareHint: 'Терминал рисуется видеокартой (WebGL): быстрее прокрутка и вывод. Отключите, если текст отображается некорректно. Ссылки открываются по Ctrl+клику.',
    },
  },
})
