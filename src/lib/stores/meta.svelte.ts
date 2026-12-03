import { error } from '@sveltejs/kit';
import { api } from '$lib/api/api';
import { DEFAULT_ZONE, setDisplayZone } from '$lib/i18n/format-date';

/**
 * What the wyo server tells about itself (`GET /api/v1/meta`), read once for every screen: its version, which the menu shows, and
 * whether the connection to a fulfilment centre is on («Внешний API», the exchange, the hand-overs). The connection is switched off
 * in every released wyo server (Plan 8a), so until the answer is in, and while it cannot be read, it counts as off, as a release
 * has it. It also tells the time zone every date is written in (`timeZone`: Moscow's, not chosen, until the owner chooses one on
 * «Настройки»); reading it hands the zone to the one formatting module (`src/lib/i18n/format-date.ts`), and `setTimeZone` does the
 * same after the owner saves a zone, so the line under the header and every date follow at once, with no reload.
 */
class MetaState {
    version = $state<string | null>(null);
    fulfilmentCentre = $state(false);
    timeZone = $state({ name: DEFAULT_ZONE, chosen: false });
    /** Whether the zone is the wyo server's answer (or the owner's save), not the Moscow's it counts in before that: a screen that says which zone is chosen waits for it. */
    timeZoneKnown = $state(false);
    #read: Promise<void> | null = null;

    /** Reads the answer the first time it is called; a call while it is being read waits for the same read. */
    load(): Promise<void> {
        this.#read ??= api.getMeta().then((answer) => {
            if (answer.ok) {
                this.version = answer.data.version;
                this.fulfilmentCentre = answer.data.fulfilmentCentre;
                this.setTimeZone(answer.data.timeZone.name, answer.data.timeZone.chosen);
            } else {
                this.#read = null;
            }
        });
        return this.#read;
    }

    /** The zone the owner saved (`chosen`), or the one the wyo server answered; every date written from now on follows it. */
    setTimeZone(name: string, chosen = true): void {
        this.timeZone = { name, chosen };
        this.timeZoneKnown = true;
        setDisplayZone(name);
    }

    /** Back to before the first answer: for tests. */
    reset(): void {
        this.version = null;
        this.fulfilmentCentre = false;
        this.timeZone = { name: DEFAULT_ZONE, chosen: false };
        this.timeZoneKnown = false;
        setDisplayZone(DEFAULT_ZONE);
        this.#read = null;
    }
}

export const meta = new MetaState();

/**
 * Whether a screen draws the connection to a fulfilment centre — its menu items, its pages, the column «Обмен», the filter
 * «Требуют внимания», its card and step on «Обзор», its choice in «Журнал запросов» and the fact «Доступ». Every screen asks this
 * one function.
 */
export function fulfilmentCentreShown(): boolean {
    return meta.fulfilmentCentre;
}

/**
 * The guard of the pages of the connection to a fulfilment centre, «Внешний API» and «Передачи», called first by their `load`:
 * while the connection is off, which it is in every release, the page answers as an address no page has — the wyo interface's own
 * «page not found» (`src/routes/+error.svelte`) — and reads nothing of the connection.
 */
export async function requireFulfilmentCentre(): Promise<void> {
    await meta.load();
    if (!fulfilmentCentreShown()) error(404);
}
