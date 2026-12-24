// The languages of the interface and the rule their texts follow: all languages have the same keys.
//
// One file per language in locales/. English is the schema: a key that another language lacks, or has in
// addition, is a compile error at that key, so a text cannot be added to one language only. How to add a
// language: docs/TRANSLATING.md.
import type { en } from './locales/en'

export const LANGS = ['en', 'ru', 'de', 'es'] as const
export type Lang = (typeof LANGS)[number]

/** The language of the keys, and the one shown when a text is missing. */
export const DEFAULT_LANG = 'en' satisfies Lang

/** The keys of T with any text as a leaf. */
type SameKeys<T> = { [K in keyof T]: T[K] extends string ? string : SameKeys<T[K]> }

/** The texts of one language. */
export type Messages = SameKeys<typeof en>
