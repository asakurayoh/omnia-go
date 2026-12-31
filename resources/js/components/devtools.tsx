import { lazy, Suspense } from 'react';

const DevtoolsMenu = lazy(() => import('@/components/devtools-menu'));

/** Loads the menu on demand, so that production never downloads it. */
export function Devtools() {
    return (
        <Suspense>
            <DevtoolsMenu />
        </Suspense>
    );
}
