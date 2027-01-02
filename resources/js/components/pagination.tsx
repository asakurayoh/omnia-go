import { Link } from '@inertiajs/react';
import { ChevronLeftIcon, ChevronRightIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { useTranslate } from '@/lib/translate';
import { cn } from '@/lib/utils';

/** What a page of a list holds, as a `Paginator` of the framework writes it. */
export interface Paginated<Item> {
    data: Item[];
    current_page: number;
    last_page: number;
    prev_page_url: string | null;
    next_page_url: string | null;
    /** The previous page, the numbers with their gaps, then the next page. */
    links: { url: string | null; label: string; active: boolean }[];
}

/** The links to the pages of a list, which open at their top. Nothing when everything is on one page. */
export function Pagination({ pages }: { pages: Omit<Paginated<unknown>, 'data'> }) {
    const t = useTranslate();
    if (pages.last_page <= 1) {
        return null;
    }

    return (
        <nav aria-label={t('Pagination')} className="flex items-center justify-between gap-2 sm:justify-center">
            <Step url={pages.prev_page_url}>
                <ChevronLeftIcon data-icon="inline-start" />
                {t('Previous')}
            </Step>
            {/* Small screens have no room for the numbers. */}
            <p className="text-sm text-muted-foreground sm:hidden">
                {t('Page :page of :count', { page: pages.current_page, count: pages.last_page })}
            </p>
            <ul className="flex items-center gap-1 max-sm:hidden">
                {pages.links.slice(1, -1).map(({ url, label, active }, index) => (
                    <li key={index}>
                        {url ? (
                            <Link
                                href={url}
                                aria-label={t('Page :page', { page: label })}
                                aria-current={active ? 'page' : undefined}
                                className={cn(
                                    buttonVariants({ variant: active ? 'outline' : 'ghost' }),
                                    'min-w-8 tabular-nums',
                                )}
                            >
                                {label}
                            </Link>
                        ) : (
                            <span aria-hidden className="px-1 text-muted-foreground">
                                …
                            </span>
                        )}
                    </li>
                ))}
            </ul>
            <Step url={pages.next_page_url}>
                {t('Next')}
                <ChevronRightIcon data-icon="inline-end" />
            </Step>
        </nav>
    );
}

/** The previous or the next page. At either end, a disabled button keeps its place. */
function Step({ url, children }: { url: string | null; children: ReactNode }) {
    return url ? (
        <Link href={url} className={buttonVariants({ variant: 'ghost' })}>
            {children}
        </Link>
    ) : (
        <Button variant="ghost" disabled>
            {children}
        </Button>
    );
}
