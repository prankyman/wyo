import type { INavItemData, TNavSection } from './types';

/**
 * The menu's data without its icons: the label, the address, the `data-test` id and the rules. It is apart from the icons so
 * that the translation function (`menuPlaceText`, `src/lib/i18n/menu-places.ts`) can read the menu without loading an icon;
 * `nav-items.ts` adds the icons and is what the menu draws from.
 *
 * This is the ONE list of the menu, for both the computer's left column and the phone's bottom strip. A later plan adds its
 * item here and nowhere else; the menu, the phone strip and every text that tells where something is in the menu follow. An item
 * that `needs` the connection to a fulfilment centre is drawn only while it is on, which no release is (`shownNavItems`).
 */
export const NAV_ITEM_DATA = [
    { labelKey: 'nav.overview', href: '/', testId: 'nav-overview', phoneTab: 1 },
    { labelKey: 'nav.orders', href: '/orders', testId: 'nav-orders', phoneTab: 2 },
    { labelKey: 'nav.stock', href: '/stock', testId: 'nav-stock', phoneTab: 4 },
    { labelKey: 'nav.purchase', href: '/purchase', testId: 'nav-purchase', phoneTab: 5 },
    { labelKey: 'nav.profit', href: '/profit', testId: 'nav-profit', phoneTab: 3 },
    { labelKey: 'nav.handovers', href: '/handovers', testId: 'nav-handovers', needs: 'fulfilmentCentre' },
    { labelKey: 'nav.marketplaces', href: '/marketplaces', testId: 'nav-marketplaces' },
    { labelKey: 'nav.externalApi', href: '/external-api', testId: 'nav-external-api', needs: 'fulfilmentCentre' },
    { labelKey: 'nav.journal', href: '/journal', testId: 'nav-journal' },
    { labelKey: 'nav.settings', href: '/settings', testId: 'nav-settings' }
] as const satisfies readonly INavItemData[];

/** The menu's groups in the order they are drawn. None is needed for eight items. */
export const NAV_SECTIONS: readonly TNavSection[] = [];

/** The label of each group, written out so the check for unused message keys finds every one. */
export const NAV_SECTION_LABEL_KEYS: Readonly<Record<TNavSection, string>> = {};
