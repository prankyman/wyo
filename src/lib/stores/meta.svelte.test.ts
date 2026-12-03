import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { getMeta: vi.fn() }
}));

import { api } from '$lib/api/api';
import { DEFAULT_ZONE, displayZone, formatDateTime, setDisplayZone } from '$lib/i18n/format-date';
import { metaAnswer } from '$test/support/meta';
import { fulfilmentCentreShown, meta, requireFulfilmentCentre } from './meta.svelte';

const getMeta = vi.mocked(api.getMeta);

beforeEach(() => meta.reset());
afterEach(() => setDisplayZone(DEFAULT_ZONE));
afterEach(() => getMeta.mockReset());

describe('meta', () => {
    it('reads the version and the switched-on connection once, however many screens ask at the same moment', async () => {
        expect([meta.version, fulfilmentCentreShown()]).toEqual([null, false]);
        getMeta.mockResolvedValue(metaAnswer(true));

        await Promise.all([meta.load(), meta.load()]);
        await meta.load();

        expect(getMeta).toHaveBeenCalledOnce();
        expect([meta.version, fulfilmentCentreShown()]).toEqual(['dev', true]);
    });

    it('keeps the connection off for a release, as the wyo server answers it', async () => {
        getMeta.mockResolvedValue(metaAnswer(false, { version: '1.4.2', mode: 'release' }));

        await meta.load();

        expect([meta.version, fulfilmentCentreShown()]).toEqual(['1.4.2', false]);
    });

    it('keeps the connection off when the answer does not come, and asks again the next time', async () => {
        getMeta.mockResolvedValueOnce({ ok: false, status: 0, refusal: { code: 'network' } });
        await meta.load();
        expect([meta.version, fulfilmentCentreShown()]).toEqual([null, false]);

        getMeta.mockResolvedValueOnce(metaAnswer(true));
        await meta.load();
        expect(getMeta).toHaveBeenCalledTimes(2);
        expect(fulfilmentCentreShown()).toBe(true);
    });
});

describe('meta, the time zone', () => {
    it("is Moscow's, not chosen and not yet known, until the answer is in", () => {
        expect(meta.timeZone).toEqual({ name: 'Europe/Moscow', chosen: false });
        expect(meta.timeZoneKnown).toBe(false);
        expect(displayZone()).toBe('Europe/Moscow');
    });

    it('is read from the answer, and every date the interface writes follows it', async () => {
        getMeta.mockResolvedValue(metaAnswer(false, { timeZone: { name: 'Asia/Krasnoyarsk', chosen: true } }));

        await meta.load();

        expect(meta.timeZone).toEqual({ name: 'Asia/Krasnoyarsk', chosen: true });
        expect(meta.timeZoneKnown).toBe(true);
        expect(displayZone()).toBe('Asia/Krasnoyarsk');
        expect(formatDateTime('2026-11-18T12:00:00.000Z', 'ru')).toContain('19:00');
    });

    it('is set again after the owner saves one, as chosen, with no new read of the answer', async () => {
        getMeta.mockResolvedValue(metaAnswer(false));
        await meta.load();
        expect(meta.timeZone.chosen).toBe(false);

        meta.setTimeZone('Asia/Omsk');

        expect(meta.timeZone).toEqual({ name: 'Asia/Omsk', chosen: true });
        expect(displayZone()).toBe('Asia/Omsk');
        expect(getMeta).toHaveBeenCalledOnce();
    });

    it("goes back to Moscow's, not chosen, on reset", () => {
        meta.setTimeZone('Asia/Omsk');

        meta.reset();

        expect(meta.timeZone).toEqual({ name: 'Europe/Moscow', chosen: false });
        expect(meta.timeZoneKnown).toBe(false);
        expect(displayZone()).toBe('Europe/Moscow');
    });
});

describe('requireFulfilmentCentre, the guard of the pages of the connection', () => {
    it('lets the page open while the connection is on', async () => {
        getMeta.mockResolvedValue(metaAnswer(true));

        await expect(requireFulfilmentCentre()).resolves.toBeUndefined();
    });

    it('answers the page as one that does not exist (404) while the connection is off', async () => {
        getMeta.mockResolvedValue(metaAnswer(false));

        await expect(requireFulfilmentCentre()).rejects.toMatchObject({ status: 404 });
    });
});
