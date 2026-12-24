import type { Lang, Messages } from '../schema'
import { de } from './de'
import { en } from './en'
import { es } from './es'
import { ru } from './ru'

/** All texts of the interface, by language. */
export const messages: Record<Lang, Messages> = { en, ru, de, es }
