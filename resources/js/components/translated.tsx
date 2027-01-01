import { Fragment, type ReactNode } from 'react';

import { type Text, useTranslate } from '@/lib/translate';

/** A translated sentence whose `:name` placeholders hold elements, such as an email in bold. */
export function Translated({ text, values }: { text: Text; values: Record<string, ReactNode> }) {
    const t = useTranslate();

    return t(text)
        .split(/(:\w+)/)
        .map((part, index) => {
            const name = part.slice(1);

            return (
                <Fragment key={index}>
                    {part.startsWith(':') && Object.hasOwn(values, name) ? values[name] : part}
                </Fragment>
            );
        });
}
