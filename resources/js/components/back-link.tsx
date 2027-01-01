import { Link } from '@inertiajs/react';
import { ArrowLeftIcon } from 'lucide-react';

import { buttonVariants } from '@/components/ui/button';
import { cn } from '@/lib/utils';

/** The link above the title of a page, to the page that leads to it. */
export function BackLink({ href, children }: { href: string; children: string }) {
    return (
        <Link
            href={href}
            className={cn(
                buttonVariants({ variant: 'link' }),
                'max-w-full px-0 text-muted-foreground has-data-[icon=inline-start]:pl-0',
            )}
        >
            <ArrowLeftIcon data-icon="inline-start" />
            <span className="truncate">{children}</span>
        </Link>
    );
}
