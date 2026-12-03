import { meta } from '$lib/stores/meta.svelte';
import type { LayoutLoad } from './$types';

/**
 * The signed-in owner's pages are drawn only when the wyo server has told the time zone the owner chose (`GET /api/v1/meta`,
 * Plan 12): every date and time is written in that zone, and a date already drawn is not drawn again when the zone arrives. When
 * the answer cannot be read the pages are still drawn, in Moscow's zone, and the layout reads it again after the sign-in.
 */
export const load: LayoutLoad = async () => {
    await meta.load();
    return {};
};
