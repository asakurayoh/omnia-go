import { router } from '@inertiajs/react';
import { useState } from 'react';

import { toast } from '@/lib/toast';
import { useTranslate } from '@/lib/translate';

/** The rows in the order to show, and the function that saves a new one at the address. */
export function useOrder<Row extends { id: number }>(saved: Row[], address: string) {
    const t = useTranslate();
    const [chosen, setChosen] = useState<Row[]>();

    function reorder(next: Row[]) {
        const failed = () => {
            toast.error(t('The new order could not be saved.'));

            // Nothing else to show: the toast says it.
            return false;
        };

        setChosen(next);
        router.put(
            address,
            { ids: next.map((row) => row.id) },
            {
                preserveScroll: true,
                onError: failed,
                onHttpException: failed,
                onNetworkError: failed,
                // Back to the order of the server, unless a later choice is being saved.
                onFinish: () => setChosen((current) => (current === next ? undefined : current)),
            },
        );
    }

    return [chosen ?? saved, reorder] as const;
}
