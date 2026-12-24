import type { HelpSection } from '../../models/helpModel'
import type { Lang } from '../schema'
import { enHelpDoc } from './en'
import { ruHelpDoc } from './ru'

/** The in-app help in every language of the interface. */
export const helpDocs: Record<Lang, HelpSection[]> = { en: enHelpDoc, ru: ruHelpDoc }
