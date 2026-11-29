import { requireFulfilmentCentre } from '$lib/stores/meta.svelte';
import type { PageLoad } from './$types';

/**
 * «Внешний API» reads its sections itself, once it is drawn. While the connection to a fulfilment centre is switched off, as in
 * every release, the page does not exist (`requireFulfilmentCentre`): it answers as an address no page has.
 */
export const load: PageLoad = async () => {
    await requireFulfilmentCentre();
    return {};
};
