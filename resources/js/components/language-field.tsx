import type { ComponentProps } from 'react';

import { FieldError } from '@/components/field-error';
import { LanguageControl } from '@/components/language-control';

/** The choice of a language in a form, with its label and its error. */
export function LanguageField({
    label,
    error,
    value,
    ...props
}: Omit<ComponentProps<typeof LanguageControl>, 'labelledBy'> & { label: string; error?: string }) {
    return (
        <div className="flex flex-col gap-2">
            <p id="language-label" className="text-sm leading-none font-medium">
                {label}
            </p>
            <LanguageControl value={value} labelledBy="language-label" {...props} />
            <input type="hidden" name="language" value={value} />
            <FieldError id="language-error" message={error} />
        </div>
    );
}
