import { t } from '$lib/i18n/i18n';
import type { TLocale } from '$lib/i18n/types';
import { zoneLabel } from '$lib/i18n/zone';

/**
 * How one choice of a choice setting is named in its drop-down. By default it is the text `settings.<key>.choice.<choice>`. A
 * setting whose choices are not texts of wyo's own but things `Intl` can name gives its own way here: the zones of
 * `time.zone` are named by their city and their distance from Greenwich, which `Intl` counts for today, so a zone added to the
 * list the wyo server offers needs no text and a country that moves its clocks is followed.
 */
const OWN_LABELS: Readonly<Record<string, (choice: string, lang: TLocale) => string>> = {
    'time.zone': (choice, lang) => zoneLabel(choice, lang)
};

export function choiceLabel(settingKey: string, choice: string, lang: TLocale): string {
    return OWN_LABELS[settingKey]?.(choice, lang) ?? t(`settings.${settingKey}.choice.${choice}`, lang);
}
