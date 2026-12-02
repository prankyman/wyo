import { hasMessage, t } from '$lib/i18n/i18n';
import type { TLocale } from '$lib/i18n/types';

/**
 * A marketplace's name: its own text `marketplace.<code>.name`, found by the adapter's code (rule R6: the screens never write a
 * marketplace's name), or the code itself when the adapter has no text yet, so two marketplaces are still told apart. The one
 * function every screen, list and file names a marketplace with.
 */
export function marketplaceName(code: string, lang?: TLocale): string {
    const key = `marketplace.${code}.name`;

    return hasMessage(key, lang) ? t(key, lang) : code;
}
