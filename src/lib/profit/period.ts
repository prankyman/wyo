/**
 * The periods of «Прибыль» that one press chooses, counted from today's day in the browser. A period is its first and its last
 * day, both included, as `YYYY-MM-DD` — the form the wyo server's calls (`from`, `to`) and the page's address use. The counting
 * is on the calendar's days (`Date`'s local fields), never on a number of milliseconds, so a day of 23 or 25 hours at a change
 * of the clock cannot move a period by a day.
 */

/** The presets in the order the picker draws them. */
export const PERIOD_PRESETS = ['yesterday', 'week', 'month30', 'thisMonth', 'lastMonth'] as const;
export type TPeriodPreset = (typeof PERIOD_PRESETS)[number];

export interface IPeriod {
    from: string;
    to: string;
}

/** The local calendar day of a moment as `YYYY-MM-DD`. */
export function dayText(moment: Date): string {
    const month = String(moment.getMonth() + 1).padStart(2, '0');
    const day = String(moment.getDate()).padStart(2, '0');
    return `${moment.getFullYear()}-${month}-${day}`;
}

/** The day `shift` days from `moment` (negative: before it), at midday so that no change of the clock moves it. */
function shifted(moment: Date, shift: number): Date {
    return new Date(moment.getFullYear(), moment.getMonth(), moment.getDate() + shift, 12);
}

/** The first and last day of a preset, counted from `today`. */
export function periodOf(preset: TPeriodPreset, today: Date): IPeriod {
    switch (preset) {
        case 'yesterday':
            return { from: dayText(shifted(today, -1)), to: dayText(shifted(today, -1)) };
        case 'week':
            return { from: dayText(shifted(today, -6)), to: dayText(today) };
        case 'month30':
            return { from: dayText(shifted(today, -29)), to: dayText(today) };
        case 'thisMonth':
            return { from: dayText(new Date(today.getFullYear(), today.getMonth(), 1, 12)), to: dayText(today) };
        case 'lastMonth':
            return {
                from: dayText(new Date(today.getFullYear(), today.getMonth() - 1, 1, 12)),
                // Day 0 of this month is the last day of the month before.
                to: dayText(new Date(today.getFullYear(), today.getMonth(), 0, 12))
            };
    }
}

/** The preset a period is, or `custom` when it is none of them. */
export function presetOf(from: string, to: string, today: Date): TPeriodPreset | 'custom' {
    return (
        PERIOD_PRESETS.find((preset) => {
            const period = periodOf(preset, today);
            return period.from === from && period.to === to;
        }) ?? 'custom'
    );
}
