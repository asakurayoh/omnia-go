import type { Page } from '@inertiajs/core';
import { router } from '@inertiajs/react';
import { lazy, Suspense, useEffect, useState } from 'react';

import type { Language } from '@/lib/translate';
import type { Place } from '@/types/place';

const DevtoolsMenu = lazy(() => import('@/components/devtools-menu'));
const DevtoolsSignInCode = lazy(() => import('@/components/devtools-sign-in-code'));

/** The `devtools` shared prop, from `bootstrap/app.go`. */
export interface DevtoolsAddresses {
    /** The links of the menu. An empty one is hidden. */
    admin: string;
    mailpit: string;
    components: string;
    /** Where to save the language of the page, which is the one of its place. */
    language: string;
}

/** Loads the devtools on demand, so that production never downloads them. */
export function Devtools({ initialPage }: { initialPage: Page }) {
    const page = useCurrentPage(initialPage);
    // The path of the page that asks for a sign-in code, which its place prefixes.
    const codePath = page.component === 'Sessions/Create' ? `${(page.props.place as Place).path}/sign-in/code` : null;

    return (
        <>
            {/* Apart, so that loading the code never hides the menu. */}
            <Suspense>
                {codePath !== null && <DevtoolsSignInCode key={codePath} url={`${codePath}/mailpit`} />}
            </Suspense>
            <Suspense>
                <DevtoolsMenu
                    addresses={page.props.devtools as DevtoolsAddresses}
                    language={page.props.locale as Language}
                />
            </Suspense>
        </>
    );
}

/** The devtools are outside the page, which they therefore follow through the router. */
function useCurrentPage(initialPage: Page) {
    const [page, setPage] = useState(initialPage);

    useEffect(() => {
        const stopSuccess = router.on('success', (event) => setPage(event.detail.page));
        // The browser's back and forward buttons only fire this one.
        const stopNavigate = router.on('navigate', (event) => setPage(event.detail.page));

        return () => {
            stopSuccess();
            stopNavigate();
        };
    }, []);

    return page;
}
