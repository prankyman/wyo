import { hasMessage, t } from './i18n';
import { formatDateTime } from './format-date';
import type { TLocale } from './types';

/**
 * How a time zone is named for the reader: its city, its distance from Greenwich and the time on its clock. The city is wyo's own
 * text of the zone (`zone.city.<IANA name>`); a zone wyo has no text for is named by `Intl`, so a zone added to the list the
 * wyo server offers is drawn with no change here. The distance is counted by `Intl` for the moment shown and never typed in, so a
 * country that moves its clocks is followed.
 */

/** `UTC+7`, `UTC+5:30`, `UTC-3`, `UTC` for the zone's distance from Greenwich at `at`; the zone's own name when no zone has it. */
export function zoneOffsetText(name: string, at: Date): string {
    try {
        const part = new Intl.DateTimeFormat('en', { timeZone: name, timeZoneName: 'shortOffset' })
            .formatToParts(at)
            .find((candidate) => candidate.type === 'timeZoneName')?.value;
        const found = /^GMT(?:([+-])(\d{1,2})(?::(\d{2}))?)?$/.exec(part ?? '');
        if (!found) return name;
        const [, sign, hours, minutes] = found;
        if (sign === undefined || (Number(hours) === 0 && !Number(minutes))) return 'UTC';
        return `UTC${sign}${Number(hours)}${minutes ? `:${minutes}` : ''}`;
    } catch {
        return name;
    }
}

/**
 * The city of a zone: wyo's text when it has one, else the short name `Intl` gives the zone in the reader's language — the country,
 * or the city in a country of several zones («Германия», «Лос-Анджелес», «Алматы»), different for each of the world's zones the wyo
 * server offers — else the zone's own name.
 */
export function zoneCity(name: string, lang: TLocale): string {
    const key = `zone.city.${name}`;
    if (hasMessage(key, lang)) return t(key, lang);
    try {
        const short = new Intl.DateTimeFormat(lang, { timeZone: name, timeZoneName: 'shortGeneric' })
            .formatToParts(new Date())
            .find((candidate) => candidate.type === 'timeZoneName')?.value;
        return short ?? name;
    } catch {
        return name;
    }
}

/** «Красноярск (UTC+7)»: how «Настройки» names a zone in its drop-down. */
export function zoneLabel(name: string, lang: TLocale, at: Date = new Date()): string {
    return `${zoneCity(name, lang)} (${zoneOffsetText(name, at)})`;
}

/** «14:05 · Красноярск, UTC+7»: the line under the header, with the time on the zone's own clock. */
export function zoneClockText(name: string, lang: TLocale, at: Date = new Date()): string {
    const time = formatDateTime(at, lang, { hour: '2-digit', minute: '2-digit', timeZone: name });
    return `${time} · ${zoneCity(name, lang)}, ${zoneOffsetText(name, at)}`;
}
