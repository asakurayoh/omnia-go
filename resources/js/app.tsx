import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { Devtools } from '@/components/devtools';
import { AppLayout } from '@/layouts/app-layout';
import { followDocumentLanguage } from '@/lib/document-language';

// The server-side rendering has no document to follow.
if (typeof document !== 'undefined') {
    followDocumentLanguage();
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
