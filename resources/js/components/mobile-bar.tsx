import type { ReactNode } from 'react';

import { Wordmark } from '@/components/wordmark';
import { useHidingBar } from '@/lib/use-hiding-bar';

/** The bar at the top of small screens, with the logo and the buttons that it is given. */
export function MobileBar({ children }: { children?: ReactNode }) {
    const { ref, show } = useHidingBar<HTMLElement>();

    return (
        <header
            ref={ref}
            onFocus={show}
            className="fixed inset-x-0 top-0 z-30 flex h-13 items-start justify-between bg-muted px-[11px] data-covering:shadow-[0_3px_12px_rgb(0_0_0/0.16)] motion-safe:data-sliding:transition-transform motion-safe:data-sliding:duration-200 motion-safe:data-sliding:ease-out md:hidden dark:bg-sidebar dark:data-covering:shadow-[0_3px_12px_rgb(0_0_0/0.9)]"
        >
            <Wordmark className="mt-2.5 h-8 w-[64.7px]" />
            <div className="mt-[11px] flex gap-1.5">{children}</div>
        </header>
    );
}
