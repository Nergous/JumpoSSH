// Terminal extras: search, links, font size, rendering. Mounted as `termx: enTerm` (keys are `termx.<...>`; the session messages live under `term` in en.ts).
// vue-i18n: never write the characters { } @ | $ outside of {param} placeholders.
export const enTerm = {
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
}
