import { router } from '@inertiajs/react';

/** Keeps the language and the title of the document those of the page: Inertia's visits don't load it again. */
export function followDocumentLanguage() {
    // The browser's back and forward buttons only fire `navigate`.
    for (const event of ['success', 'navigate'] as const) {
        router.on(event, ({ detail }) => {
            document.documentElement.lang = detail.page.props.locale as string;
        });
    }

    // Inertia leaves the title as it is when a visit comes back to the same address, as a change of language does.
    router.on('success', ({ detail }) => {
        const head = detail.page.props.head;
        if (Array.isArray(head)) {
            document.title = new DOMParser().parseFromString(head.join(''), 'text/html').title;
        }
    });
}
