import type { ReactNode } from 'react';

import { FlashToaster } from '@/components/flash-toaster';

/** What surrounds every page. Inertia keeps it from one page to the next, and the notifications with it. */
export function AppLayout({ children }: { children: ReactNode }) {
    return (
        <>
            {children}
            <FlashToaster />
        </>
    );
}
