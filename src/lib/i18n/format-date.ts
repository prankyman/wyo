/**
 * The one place dates are turned into text. The `locale` argument every caller passes is the LANGUAGE CODE of the page
 * (`lang` in a component), never a regional tag, never a ternary, never omitted: `locale-argument-policy.test.ts` fails the
 * build on all three.
 *
 * Presets name the option shapes in use. Pass `{}` to get Intl's own numeric default, which is what a bare
 * `toLocaleDateString(locale)` produces.
 *
 * EVERY MOMENT IS WRITTEN IN THE ZONE THE OWNER CHOSE on «Настройки» (the wyo server tells it in `GET /api/v1/meta`, the meta store
 * hands it to `setDisplayZone`): until one is chosen it is Moscow's. A caller's own `timeZone` in its options wins (`formatIsoDay`
 * keeps `UTC`: a calendar day stays the day it is).
 */

/** The zone wyo writes and counts in until the owner chooses one. */
export const DEFAULT_ZONE = 'Europe/Moscow';

let zone = DEFAULT_ZONE;

/** The zone every moment is written in now (an IANA name such as `Asia/Novosibirsk`). */
export function displayZone(): string {
    return zone;
}

/**
 * Chooses the zone every moment is written in. A name no zone has is ignored, so a wrong answer can never stop a page from
 * drawing: the zone stays as it was.
 */
export function setDisplayZone(name: string): void {
    try {
        new Intl.DateTimeFormat('en', { timeZone: name });
    } catch {
        return;
    }
    zone = name;
}

export const DATE_FORMAT: Intl.DateTimeFormatOptions = { day: '2-digit', month: 'short', year: 'numeric' };
export const DATE_TIME_FORMAT: Intl.DateTimeFormatOptions = { ...DATE_FORMAT, hour: '2-digit', minute: '2-digit' };
/** `Sep 7, 2026`. */
export const DATE_FORMAT_NATURAL: Intl.DateTimeFormatOptions = { year: 'numeric', month: 'short', day: 'numeric' };
export const DATE_TIME_FORMAT_NATURAL: Intl.DateTimeFormatOptions = {
    ...DATE_FORMAT_NATURAL,
    hour: '2-digit',
    minute: '2-digit'
};
/** `7 September 2026`. */
export const DATE_FORMAT_LONG: Intl.DateTimeFormatOptions = { year: 'numeric', month: 'long', day: 'numeric' };

/**
 * The year, the month (1 to 12) and the day of the month that `moment` has in the chosen zone. The digits are read in a language
 * of their own choosing, so the result never depends on the page's language: it is a count, not a text.
 */
export function zoneCalendarDay(moment: Date): { year: number; month: number; day: number } {
    const parts = new Intl.DateTimeFormat('en', {
        timeZone: zone,
        year: 'numeric',
        month: 'numeric',
        day: 'numeric'
    }).formatToParts(moment);
    const part = (type: string) => Number(parts.find((candidate) => candidate.type === type)?.value);
    return { year: part('year'), month: part('month'), day: part('day') };
}

export function formatDate(
    value: string | Date,
    locale: string,
    options: Intl.DateTimeFormatOptions = DATE_FORMAT
): string {
    return new Date(value).toLocaleDateString(locale, { timeZone: zone, ...options });
}

export function formatDateTime(
    value: string | Date,
    locale: string,
    options: Intl.DateTimeFormatOptions = DATE_TIME_FORMAT
): string {
    return new Date(value).toLocaleString(locale, { timeZone: zone, ...options });
}

/**
 * The same text cut into its pieces - day, month, year, hour, minute, the AM/PM marker and the literal characters between
 * them - for code that must know the ORDER the language writes them in, not only the finished text.
 */
export function formatDateParts(
    value: string | Date,
    locale: string,
    options: Intl.DateTimeFormatOptions
): Intl.DateTimeFormatPart[] {
    return new Intl.DateTimeFormat(locale, { timeZone: zone, ...options }).formatToParts(new Date(value));
}

/**
 * A calendar day `YYYY-MM-DD` in the reader's language: «07 нояб. 2026 г.». The day is read at midnight UTC and written in
 * UTC, so no time zone can move it to the day before.
 */
export function formatIsoDay(day: string, locale: string): string {
    return formatDate(`${day}T00:00:00.000Z`, locale, { ...DATE_FORMAT, timeZone: 'UTC' });
}

/** A calendar day `YYYY-MM-DD` in digits, as the language writes them: «11.09.2024». Read and written in UTC, like `formatIsoDay`. */
export function formatIsoDayNumeric(day: string, locale: string): string {
    return formatDate(`${day}T00:00:00.000Z`, locale, {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
        timeZone: 'UTC'
    });
}
