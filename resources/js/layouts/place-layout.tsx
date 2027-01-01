import type { ReactNode } from 'react';

import { UserMenu } from '@/components/user-menu';
import { Wordmark } from '@/components/wordmark';
import type { Place } from '@/types/place';

/** The top bar and the content of the pages of a place, once signed in. */
export function PlaceLayout({ place, children }: { place: Place; children: ReactNode }) {
    return (
        <div className="min-h-dvh bg-background text-foreground">
            <header className="border-b">
                {/* The letters of the logo sit low in its box: the label shares their baseline, and the button their middle. */}
                <div className="mx-auto flex h-16 max-w-4xl items-start justify-between gap-3 px-4 pt-4 sm:px-6">
                    <div className="flex min-w-0 items-baseline gap-3">
                        <Wordmark className="h-8 w-16 shrink-0" />
                        <span aria-hidden className="-translate-y-[5px] text-border">
                            |
                        </span>
                        <span className="-translate-y-[5px] truncate text-sm font-medium">{place.label}</span>
                    </div>
                    <div className="mt-[7px]">
                        <UserMenu place={place} />
                    </div>
                </div>
            </header>
            <main className="mx-auto flex max-w-4xl flex-col gap-6 px-4 py-8 sm:px-6">{children}</main>
        </div>
    );
}
