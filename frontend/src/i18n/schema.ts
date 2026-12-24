// The languages of the interface and the rule every group of texts follows: all languages have the same keys.
//
// A group of texts is one file in messages/ with every language side by side:
//
//   export const sftp = defineMessages({
//     en: { title: 'Files', ... },
//     ru: { title: '...', ... },
//   })
//
// English is the schema. A key that another language lacks, or has in addition, is a compile error at that
// key, so a text cannot be added to one language only. To add a language, add its code to LANGS: the
// compiler then lists every group (and the help in help/) that has no texts for it yet.

export const LANGS = ['en', 'ru'] as const
export type Lang = (typeof LANGS)[number]

/** The language of the keys, and the one shown when a text is missing. */
export const DEFAULT_LANG = 'en' satisfies Lang

/** Texts by key; a key holds a text or a group of keys. */
export interface MessageTree {
  [key: string]: string | MessageTree
}

/** The keys of T with any text as a leaf. */
type SameKeys<T> = { [K in keyof T]: T[K] extends string ? string : SameKeys<T[K]> }

/** Declares one group of texts in every language. */
export function defineMessages<T extends MessageTree>(
  texts: { [DEFAULT_LANG]: T } & { [L in Exclude<Lang, typeof DEFAULT_LANG>]: NoInfer<SameKeys<T>> },
): Record<Lang, T> {
  return texts as Record<Lang, T>
}
