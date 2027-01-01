import { LoaderCircleIcon } from 'lucide-react';
import type { ComponentProps } from 'react';

import { Button } from '@/components/ui/button';

/** A submit button that shows a spinner and refuses clicks while its form is being sent. */
export function SubmitButton({
    processing,
    children,
    ...props
}: ComponentProps<typeof Button> & { processing: boolean }) {
    return (
        <Button type="submit" disabled={processing} aria-busy={processing} {...props}>
            {processing && <LoaderCircleIcon data-icon="inline-start" className="animate-spin" />}
            {children}
        </Button>
    );
}
