/** A part of the application with its own sign-in page: see `places/place.go`. */
export interface Place {
    name: string;
    label: string;
    /** The prefix of the addresses of its pages. It is empty for a space that has a host to itself. */
    path: string;
    isSpace?: boolean;
}

/** The address of the home page of the place. */
export function homePath(place: Place) {
    return place.path || '/';
}
