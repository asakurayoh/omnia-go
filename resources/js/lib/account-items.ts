import { router } from '@inertiajs/react';
import { SettingsIcon, UserIcon } from 'lucide-react';

import type { Place } from '@/types/place';

/** The pages of the account menu, before Sign out. */
export function accountLinks(place: Place) {
    const profile = { href: `${place.path}/profile`, label: 'Profile', Icon: UserIcon };
    const settings = { href: `${place.path}/settings`, label: 'Settings', Icon: SettingsIcon };

    return place.isSpace ? [profile, settings] : [profile];
}

export function signOut(place: Place) {
    router.post(`${place.path}/sign-out`);
}
