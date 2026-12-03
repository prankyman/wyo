import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { metaAnswer } from '$test/support/meta';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { getMeta: vi.fn() }
}));

import { api } from '$lib/api/api';
import { displayZone } from '$lib/i18n/format-date';
import { meta } from '$lib/stores/meta.svelte';
import { load } from './+layout';

const getMeta = vi.mocked(api.getMeta);

const run = () => load({} as Parameters<typeof load>[0]);

beforeEach(() => meta.reset());
afterEach(() => {
    getMeta.mockReset();
    meta.reset();
});

describe('the load of the signed-in owner’s pages', () => {
    // Every date and time a page draws is written in the zone the owner chose, and a date drawn is not drawn again when the zone
    // arrives later: so no page is drawn before the wyo server has told the zone.
    it('ends only when the zone the owner chose is known, so every page draws its dates in that zone', async () => {
        getMeta.mockResolvedValue(metaAnswer(false, { timeZone: { name: 'Asia/Vladivostok', chosen: true } }));

        await run();

        expect(getMeta).toHaveBeenCalledTimes(1);
        expect(meta.timeZone).toEqual({ name: 'Asia/Vladivostok', chosen: true });
        expect(displayZone()).toBe('Asia/Vladivostok');
    });

    it('still ends when the wyo server does not answer, and the pages count in Moscow’s zone', async () => {
        getMeta.mockResolvedValue({ ok: false, status: 0, refusal: { code: 'network' } });

        await run();

        expect(meta.timeZoneKnown).toBe(false);
        expect(displayZone()).toBe('Europe/Moscow');
    });
});
