import { router } from '@inertiajs/react';
import { useState } from 'react';

import type { Language } from '@/lib/translate';

/**
 * Saves the language at the address as soon as it is chosen. Returns the one to show, which is the choice while the
 * request runs, and the function that chooses.
 */
export function useLanguageChoice(saved: Language, address: string, onSaved?: () => void) {
    const [chosen, setChosen] = useState<Language>();
    const shown = chosen ?? saved;

    function choose(next: Language) {
        if (next === shown) {
            return;
        }

        setChosen(next);
        router.put(
            address,
            { language: next },
            {
                preserveScroll: true,
                onSuccess: onSaved,
                // A later choice stays shown.
                onFinish: () => setChosen((current) => (current === next ? undefined : current)),
            },
        );
    }

    return [shown, choose] as const;
}
