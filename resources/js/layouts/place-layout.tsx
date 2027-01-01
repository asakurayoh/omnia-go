import type { ReactNode } from 'react';

import { MobileMenus } from '@/components/mobile-menus';
import { NavLinks } from '@/components/nav-links';
import { UserMenu } from '@/components/user-menu';
import { NavigationLayout } from '@/layouts/navigation-layout';
import type { Place } from '@/types/place';

/** The navigation and the content of the pages of a place, once signed in. */
export function PlaceLayout({ place, children }: { place: Place; children: ReactNode }) {
    return (
        <NavigationLayout
            buttons={<MobileMenus place={place} />}
            column={
                <>
                    {/* The padding leaves room for the focus ring, which scrolling would cut. */}
                    <NavLinks
                        place={place}
                        className="-m-1 min-h-0 flex-1 overflow-y-auto p-1"
                        linkClassName="h-9 gap-[8.5px] text-sm [&_svg]:size-4"
                    />
                    <UserMenu place={place} />
                </>
            }
        >
            {children}
        </NavigationLayout>
    );
}
