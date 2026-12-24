import type { HelpSection } from '../../models/helpModel'
import type { DEFAULT_LANG, Lang } from '../schema'
import { enHelpDoc } from './en'
import { ruHelpDoc } from './ru'

/** The in-app help. A language without it shows the English one. */
export const helpDocs: Partial<Record<Lang, HelpSection[]>> & Record<typeof DEFAULT_LANG, HelpSection[]> = { en: enHelpDoc, ru: ruHelpDoc }
