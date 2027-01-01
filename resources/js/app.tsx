import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { Devtools } from '@/components/devtools';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#71717a',
    },
    withApp: (app, { page }) => (
        <>
            {app}
            {page.props.devtools === true && (
                <Devtools mainDomain={page.props.mainDomain === true} initialPage={page} />
            )}
        </>
    ),
});
