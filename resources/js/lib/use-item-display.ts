import { useSyncExternalStore } from 'react';

export type ItemDisplay = 'list' | 'grid';

const EVENT = 'item-display';

// What was chosen since the page loaded, which a browser that refuses to store it keeps here.
const chosen = new Map<string, ItemDisplay>();

function storedDisplay(key: string): ItemDisplay {
    try {
        return localStorage.getItem(key) === 'grid' ? 'grid' : 'list';
    } catch {
        return 'list';
    }
}

function subscribe(onChange: () => void) {
    window.addEventListener(EVENT, onChange);

    return () => window.removeEventListener(EVENT, onChange);
}

/** How the items of a type are shown, which this browser remembers, and the function that changes it. */
export function useItemDisplay(typeId: number) {
    const key = `item-display:${typeId}`;
    const display = useSyncExternalStore(
        subscribe,
        () => chosen.get(key) ?? storedDisplay(key),
        () => 'list' as const,
    );

    function choose(next: ItemDisplay) {
        chosen.set(key, next);
        try {
            localStorage.setItem(key, next);
        } catch {
            // Private browsing can refuse it: the choice then lasts until the page is reloaded.
        }
        window.dispatchEvent(new Event(EVENT));
    }

    return [display, choose] as const;
}
