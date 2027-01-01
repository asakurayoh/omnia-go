import type { ReactNode } from 'react';

import { MobileBar } from '@/components/mobile-bar';
import { NavLinks } from '@/components/nav-links';
import { UserMenu } from '@/components/user-menu';
import { Wordmark } from '@/components/wordmark';
import type { Place } from '@/types/place';

/** The navigation and the content of the pages of a place, once signed in. */
export function PlaceLayout({ place, children }: { place: Place; children: ReactNode }) {
    return (
        <div className="min-h-dvh bg-background text-foreground md:bg-muted md:dark:bg-sidebar">
            <MobileBar place={place} />
            <div className="fixed inset-y-0 left-0 hidden w-60 flex-col px-3 pt-5 pb-3 md:flex">
                <Wordmark className="mb-4 ml-1 h-9 w-[72.8px] shrink-0" />
                {/* The padding leaves room for the focus ring, which scrolling would cut. */}
                <NavLinks
                    place={place}
                    className="-m-1 min-h-0 flex-1 overflow-y-auto p-1"
                    linkClassName="h-9 gap-[8.5px] text-sm [&_svg]:size-4"
                />
                <UserMenu place={place} />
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
