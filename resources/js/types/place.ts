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

/** A type of item that a page only names: `TypeLink` of `models/item_type.go`. */
export interface TypeLink {
    id: number;
    name: string;
    plural: string;
    icon: string;
}

/** What the navigation of a space links to, shared with its pages behind sign-in: see `places/menu.go`. */
export interface Menu {
    /** Those that accept a type, each with its number of items. */
    collections: { id: number; name: string; types: (TypeLink & { count: number })[] }[];
    /** Whether the space has a type or a collection to manage. */
    canOrganize: boolean;
}

/** What the first sign-in in a place still asks: `Setup` of `places/setup.go`. */
export interface Setup {
    name: boolean;
    language: boolean;
}

/** What gives access to a place: `Role` of `models/user.go`. */
export type Role = 'owner' | 'super_admin';

export const roleLabels = { owner: 'Owner', super_admin: 'Omnia admin' } satisfies Record<Role, Text>;

/** The address of the home page of the place. */
export function homePath(place: Place) {
    return place.path || '/';
}

/** The address of the list of spaces, in the admin. */
export function spacesPath(admin: Place) {
    return `${admin.path}/spaces`;
}

/** The address of the page of a collection: `CollectionPath` of `places/place.go`. */
export function collectionPath(place: Place, collectionId: number) {
    return `${place.path}/collections/${collectionId}`;
}

/** The address of the items of a type in a collection: `CollectionTypePath` of `places/place.go`. */
export function collectionTypePath(place: Place, collectionId: number, typeId: number) {
    return `${collectionPath(place, collectionId)}/item-types/${typeId}`;
}
