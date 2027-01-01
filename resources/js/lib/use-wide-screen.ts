import { useSyncExternalStore } from 'react';

// The `md` breakpoint of Tailwind CSS.
const query = '(min-width: 48rem)';

function subscribe(onChange: () => void) {
    const media = matchMedia(query);
    media.addEventListener('change', onChange);

    return () => media.removeEventListener('change', onChange);
}

/** Whether the screen is wide enough for the left column, rather than the bar of small screens. */
export function useWideScreen() {
    return useSyncExternalStore(
        subscribe,
        () => matchMedia(query).matches,
        () => false,
    );
}
