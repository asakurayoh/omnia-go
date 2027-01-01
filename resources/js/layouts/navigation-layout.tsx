import type { ReactNode } from 'react';

import { MobileBar } from '@/components/mobile-bar';
import { Wordmark } from '@/components/wordmark';

interface Props {
    /** The buttons of the bar of small screens. */
    buttons?: ReactNode;
    /** What the left column holds under the logo. */
    column?: ReactNode;
    children: ReactNode;
}

/** The left column, or the bar on small screens, around the content of a page. */
export function NavigationLayout({ buttons, column, children }: Props) {
    return (
        <div className="min-h-dvh bg-background text-foreground md:bg-muted md:dark:bg-sidebar">
            <MobileBar>{buttons}</MobileBar>
            <div className="fixed inset-y-0 left-0 hidden w-60 flex-col px-3 pt-5 pb-3 md:flex">
                <Wordmark className="mb-4 ml-1 h-9 w-[72.8px] shrink-0" />
                {column}
            </div>
            {/* Fixed behind the content, so that its corners stay on screen while the page scrolls. */}
            <div
                aria-hidden
                className="fixed inset-y-0 right-0 left-60 hidden rounded-l-[12px] bg-background shadow-[-2px_0_8px_rgb(0_0_0/0.04)] md:block dark:shadow-[-2px_0_8px_rgb(0_0_0/0.28)]"
            />
            <div className="relative pt-13 md:ml-60 md:pt-0">
                <main className="mx-auto flex max-w-4xl flex-col gap-6 px-4 py-8 sm:px-6 md:pt-[26px]">{children}</main>
            </div>
        </div>
    );
}
