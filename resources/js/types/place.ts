/** A part of the application with its own sign-in page: see `places/place.go`. */
export interface Place {
    name: string;
    /** The prefix of the addresses of its pages. It is empty for a space that has a host to itself. */
    path: string;
    isSpace?: boolean;
}

/** The signed-in account, shared with every page behind sign-in: see `places/access.go`. */
export interface Account {
    email: string;
}

/** The address of the home page of the place. */
export function homePath(place: Place) {
    return place.path || '/';
}

/** The address of the list of spaces, in the admin. */
export function spacesPath(admin: Place) {
    return `${admin.path}/spaces`;
}
