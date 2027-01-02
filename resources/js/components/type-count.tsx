import { Link } from '@inertiajs/react';

import { useItemCount } from '@/lib/item-counts';
import { typeIcon } from '@/lib/type-icons';
import { cn } from '@/lib/utils';

interface Props {
    /** The page of the type in the collection. */
    href: string;
    type: { name: string; plural: string; icon: string };
    count: number;
    className?: string;
}

/** How many items of a type a collection has, as a link to them. */
export function TypeCount({ href, type, count, className }: Props) {
    const { formatted } = useItemCount();
    const Icon = typeIcon(type.icon);

    return (
        <Link
            href={href}
            className={cn(
                'group flex min-w-0 flex-col gap-1.5 rounded-xl p-4 outline-none focus-visible:ring-3 focus-visible:ring-ring/50',
                className,
            )}
        >
            <span className="flex items-start justify-between gap-2 text-muted-foreground">
                <span className="min-w-0 wrap-anywhere group-hover:underline">
                    {count === 1 ? type.name : type.plural}
                </span>
                <Icon className="mt-0.5 size-4 shrink-0" />
            </span>
            <span className="text-4xl font-semibold tabular-nums">{formatted(count)}</span>
        </Link>
    );
}
