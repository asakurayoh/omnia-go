import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';

/** The error of a field, if any. Point the `aria-describedby` of the field to its `id`. */
export function FieldError({ id, message }: { id: string; message?: string }) {
    const [failures, setFailures] = useState(0);

    useEffect(() => router.on('error', () => setFailures((count) => count + 1)), []);

    if (!message) {
        return null;
    }

    // A new key makes screen readers announce the same error again.
    return (
        <p key={failures} id={id} role="alert" className="text-sm text-destructive">
            {message}
        </p>
    );
}
