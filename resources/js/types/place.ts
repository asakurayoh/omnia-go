import type { Text } from '@/lib/translate';

/** A part of the application with its own sign-in page: see `places/place.go`. */
export interface Place {
    /** Missing for a space, whose name only the admin shows. */
    name?: string;
    /** The prefix of the addresses of its pages. It is empty for a space that has a host to itself. */
    path: string;
    isSpace?: boolean;
}

/** The signed-in account, shared with every page behind sign-in: see `places/access.go`. */
export interface Account {
    /** Empty until the person gives it, at their first sign-in. */
    name: string;
    email: string;
}

/** What the first sign-in in a place still asks: `Setup` of `places/setup.go`. */
export interface Setup {
    name: boolean;
    language: boolean;
}

/** What gives access to a place: `Role` of `models/user.go`. */
export type Role = 'owner' | 'super_admin';

export const roleLabels = { owner: 'Owner', super_admin: 'Super admin' } satisfies Record<Role, Text>;

/** The address of the home page of the place. */
export function homePath(place: Place) {
    return place.path || '/';
}

/** The address of the list of spaces, in the admin. */
export function spacesPath(admin: Place) {
    return `${admin.path}/spaces`;
}
