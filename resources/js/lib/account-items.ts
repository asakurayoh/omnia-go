import { router } from '@inertiajs/react';
import { type LucideIcon, SettingsIcon, UserIcon } from 'lucide-react';

import type { Text } from '@/lib/translate';
import type { Place } from '@/types/place';

/** The pages of the account menu, before Sign out. Their labels are still to translate. */
export function accountLinks(place: Place): { href: string; label: Text; Icon: LucideIcon }[] {
    const profile = { href: `${place.path}/profile`, label: 'Profile' as const, Icon: UserIcon };
    const settings = { href: `${place.path}/settings`, label: 'Settings' as const, Icon: SettingsIcon };

    return [profile, settings];
}

export function signOut(place: Place) {
    router.post(`${place.path}/sign-out`);
}
