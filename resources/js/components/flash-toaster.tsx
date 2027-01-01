import { usePage } from '@inertiajs/react';
import { useEffect } from 'react';

import { Toaster } from '@/components/ui/sonner';
import { toast } from '@/lib/toast';

/** Shows the `toast` message that the server flashed to the page. */
export function FlashToaster() {
    const { flash } = usePage();

    // The Toaster subscribes in an effect of its own, which runs before this one.
    useEffect(() => {
        if (typeof flash.toast === 'string') {
            toast.success(flash.toast);
        }
    }, [flash]);

    return <Toaster />;
}
