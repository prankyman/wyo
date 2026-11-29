import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { metaAnswer } from '$test/support/meta';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { getMeta: vi.fn() }
}));

import { api } from '$lib/api/api';
import { meta } from '$lib/stores/meta.svelte';
import { load } from './+page';

const getMeta = vi.mocked(api.getMeta);
const loadPage = () => load({} as Parameters<typeof load>[0]);

beforeEach(() => meta.reset());
afterEach(() => getMeta.mockReset());

describe('the load of «Внешний API»', () => {
    it('opens the page while the connection to a fulfilment centre is switched on', async () => {
        getMeta.mockResolvedValue(metaAnswer(true));

        await expect(loadPage()).resolves.toEqual({});
    });

    it('answers the page as one that does not exist while the connection is switched off, as in every release', async () => {
        getMeta.mockResolvedValue(metaAnswer(false));

        await expect(loadPage()).rejects.toMatchObject({ status: 404 });
    });
});
