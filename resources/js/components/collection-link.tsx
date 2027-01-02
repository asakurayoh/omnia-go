import { Link } from '@inertiajs/react';

import { cn } from '@/lib/utils';
import { collectionPath, type Place } from '@/types/place';

interface Props {
    place: Place;
    collection: { id: number; name: string };
    className?: string;
}

/** The name of a collection, as a link to its page. */
export function CollectionLink({ place, collection, className }: Props) {
    return (
        <Link
            href={collectionPath(place, collection.id)}
            className={cn(
                'rounded-sm wrap-anywhere outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50',
                className,
            )}
        >
            {collection.name}
        </Link>
    );
}
