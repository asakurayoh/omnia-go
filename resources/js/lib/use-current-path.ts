import { usePage } from '@inertiajs/react';

/** The path of the current page, without its query string. */
export function useCurrentPath() {
    return usePage().url.split(/[?#]/)[0] ?? '';
}
