import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/react';

import { Devtools } from '@/components/devtools';
import { AppLayout } from '@/layouts/app-layout';
import { followDocumentLanguage } from '@/lib/document-language';

// The server-side rendering has no document to follow.
if (typeof document !== 'undefined') {
    followDocumentLanguage();
    // A page of another session, such as the admin after a space: the back button must not show the
    // earlier ones again. Only the next page of their own session could hear it from the server.
    router.on('location', ({ detail }) => {
        if (!detail.versionChange) {
            router.clearHistory();
        }
    });
}

void createInertiaApp({
    serverHead: true,
    layout: () => AppLayout,
    progress: {
        color: '#71717a',
    },
    withApp: (app, { page }) => (
        <>
            {app}
            {page.props.devtools != null && <Devtools initialPage={page} />}
        </>
    ),
});
