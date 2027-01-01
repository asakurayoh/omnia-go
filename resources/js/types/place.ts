/** A part of the application with its own sign-in page: see `places/place.go`. */
export interface Place {
    name: string;
    label: string;
    path: string;
    isSpace?: boolean;
}
