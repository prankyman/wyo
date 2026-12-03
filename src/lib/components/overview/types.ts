import type { components } from '$lib/api/wyo-api';

/** The card «Закупка» of «Обзор» (`GET /api/v1/overview/purchase`): what is due, what is soon, the nearest day and the sum to buy. */
export type TPurchaseOverview = components['schemas']['PurchaseOverview'];
