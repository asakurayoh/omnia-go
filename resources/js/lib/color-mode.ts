import { useSyncExternalStore } from 'react';

export type ColorMode = 'system' | 'light' | 'dark';

// The script in resources/views/app.html reads this key and listens to an event of the same name.
const KEY = 'color-mode';

function storedColorMode(): ColorMode {
    try {
        const mode = localStorage.getItem(KEY);

        return mode === 'light' || mode === 'dark' ? mode : 'system';
    } catch {
        return 'system';
    }
}

function subscribe(onChange: () => void) {
    window.addEventListener(KEY, onChange);

    return () => window.removeEventListener(KEY, onChange);
}

export function useColorMode(): ColorMode {
    return useSyncExternalStore(subscribe, storedColorMode, () => 'system');
}

export function setColorMode(mode: ColorMode) {
    localStorage.setItem(KEY, mode);
    window.dispatchEvent(new Event(KEY));
}
