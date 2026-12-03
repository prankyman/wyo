import { render, screen, within } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { afterEach, describe, expect, it } from 'vitest';
import type { INotificationLine } from '$lib/notifications/types';
import { meta } from '$lib/stores/meta.svelte';
import AppShell from './AppShell.svelte';

const children = createRawSnippet(() => ({ render: () => '<p data-test="page-body">страница</p>' }));
const LINE: INotificationLine = {
    key: 'a',
    kind: 'backup_none',
    urgency: 'attention',
    text: 'Нет копий',
    href: '/settings'
};

const props = (change: Partial<{ currentPath: string; lines: INotificationLine[]; version: string | null }> = {}) => ({
    lang: 'ru' as const,
    login: 'owner',
    currentPath: '/',
    lines: [],
    version: '1.2.3',
    children,
    ...change
});

afterEach(() => meta.reset());

describe('AppShell', () => {
    it('draws the top bar with the program’s name, the bell and the owner’s login, and the page between the menus', () => {
        render(AppShell, { props: props({ lines: [LINE] }) });

        const header = screen.getByTestId('app-header');
        expect(within(header).getByTestId('app-brand')).toHaveTextContent('wyo');
        expect(within(header).getByTestId('app-brand')).toHaveAttribute('href', '/');
        expect(within(header).getByTestId('notification-bell')).toHaveAttribute('data-tone', 'attention');
        expect(within(header).getByTestId('app-user-login')).toHaveAttribute('href', '/account');
        expect(within(header).getByTestId('app-user-login')).toHaveAccessibleName('owner');
        expect(within(screen.getByTestId('app-main')).getByTestId('page-body')).toBeInTheDocument();
    });

    it('draws the menu twice from one list, as a column and as a strip, both marking the open page and showing the version', () => {
        render(AppShell, { props: props({ currentPath: '/purchase' }) });

        expect(within(screen.getByTestId('app-sidebar')).getByTestId('nav-purchase')).toHaveAttribute(
            'aria-current',
            'page'
        );
        expect(within(screen.getByTestId('app-tabstrip')).getByTestId('nav-purchase-tab')).toHaveAttribute(
            'aria-current',
            'page'
        );
        expect(screen.getByTestId('nav-version')).toHaveTextContent('Версия wyo: 1.2.3');
    });

    it.each([false, true])(
        'draws «Передачи» and «Внешний API» in the menu only while the connection to a fulfilment centre is on (on: %s)',
        (on) => {
            meta.fulfilmentCentre = on;
            render(AppShell, { props: props() });

            const sidebar = within(screen.getByTestId('app-sidebar'));
            expect([
                sidebar.queryByTestId('nav-handovers') !== null,
                sidebar.queryByTestId('nav-external-api') !== null
            ]).toEqual([on, on]);
            expect(sidebar.getByTestId('nav-orders')).toBeInTheDocument();
        }
    );

    it('draws no version line before the version is known, and nothing of the language switch while one language exists', () => {
        render(AppShell, { props: props({ version: null }) });

        expect(screen.queryByTestId('nav-version')).toBeNull();
        expect(screen.queryByTestId('language-switcher')).toBeNull();
    });

    it('draws the line of the time zone under the top bar, outside it, from what the meta store holds', () => {
        meta.setTimeZone('Asia/Omsk');
        render(AppShell, { props: props() });

        const line = screen.getByTestId('zone-clock');
        expect(line).toHaveAttribute('data-zone', 'Asia/Omsk');
        expect(line).toHaveTextContent('Омск, UTC+6');
        expect(screen.queryByTestId('zone-clock-choose')).toBeNull();
        expect(screen.getByTestId('app-header')).not.toContainElement(line);
        expect(screen.getByTestId('app-header').nextElementSibling).toContainElement(line);
    });

    it("draws no line before the wyo server has said which zone is chosen, so that it never claims Moscow's wrongly", () => {
        render(AppShell, { props: props() });

        expect(screen.queryByTestId('zone-clock')).toBeNull();
    });

    it('says so on the line while no zone was chosen', () => {
        meta.setTimeZone('Europe/Moscow', false);
        render(AppShell, { props: props() });

        expect(screen.getByTestId('zone-clock')).toHaveAttribute('data-zone', 'Europe/Moscow');
        expect(screen.getByTestId('zone-clock-choose')).toBeInTheDocument();
    });
});
