import type { ComponentProps } from 'react';

import { FieldError } from '@/components/field-error';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

/** The input of a person's name, with its label and its error. */
export function NameField({
    label,
    error,
    ...props
}: ComponentProps<typeof Input> & { label: string; error?: string }) {
    return (
        <div className="flex flex-col gap-2">
            <Label htmlFor="name">{label}</Label>
            <Input
                id="name"
                name="name"
                autoComplete="name"
                required
                aria-invalid={error !== undefined}
                aria-describedby={error && 'name-error'}
                className="h-9"
                {...props}
            />
            <FieldError id="name-error" message={error} />
        </div>
    );
}
