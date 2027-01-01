import { usePage } from '@inertiajs/react';
import { useEffect } from 'react';

import { Toaster } from '@/components/ui/sonner';
import { toast } from '@/lib/toast';
import { translateMessage, useLanguage } from '@/lib/translate';

/** Shows the `toast` message that the server flashed to the page. */
export function FlashToaster() {
    const { flash } = usePage();
    const language = useLanguage();

    // The Toaster subscribes in an effect of its own, which runs before this one.
    useEffect(() => {
        if (typeof flash.toast === 'string') {
            // Flashed in English: the language of this page can differ from the one of the request that flashed it.
            toast.success(translateMessage(language, flash.toast));
        }
    }, [flash]);

    return <Toaster />;
}
