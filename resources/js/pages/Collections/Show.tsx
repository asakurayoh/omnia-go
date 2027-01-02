import { Link } from '@inertiajs/react';
import { PlusIcon, ShapesIcon } from 'lucide-react';
import { useState } from 'react';

import { EmptyState } from '@/components/empty-state';
import { ItemDialog } from '@/components/item-dialog';
import { ItemRow } from '@/components/item-row';
import { TypeCount } from '@/components/type-count';
import { Button, buttonVariants } from '@/components/ui/button';
import { PlaceLayout } from '@/layouts/place-layout';
import { useTranslate } from '@/lib/translate';
import { useAddedDate } from '@/lib/use-added-date';
import type { ListedItem, ShownType } from '@/types/item';
import { collectionTypePath, type Place } from '@/types/place';

interface CollectionType extends ShownType {
    count: number;
    /** The last one added first. */
    newest: (ListedItem & { addedAt: string })[];
}

interface Props {
    place: Place;
    collection: { id: number; name: string };
    types: CollectionType[];
    /** Whether there is a type to choose, when the collection has none. */
    spaceHasTypes: boolean;
}

export default function Show({ place, collection, types, spaceHasTypes }: Props) {
    const t = useTranslate();

    return (
        <PlaceLayout place={place}>
            <h1 className="text-2xl font-semibold wrap-anywhere">{collection.name}</h1>
            {types.length === 0 ? (
                <EmptyState
                    icon={ShapesIcon}
                    title={t('This collection has no type')}
                    description={t(
                        spaceHasTypes
                            ? 'Choose its types on the “Collections” page to add items.'
                            : 'Create an item type, then put it in this collection.',
                    )}
                >
                    <Link
                        href={`${place.path}/${spaceHasTypes ? 'collections' : 'item-types'}`}
                        className={buttonVariants()}
                    >
                        {t(spaceHasTypes ? 'Open Collections' : 'Open Item types')}
                    </Link>
                </EmptyState>
            ) : (
                types.map((type) => (
                    <TypeOverview
                        key={type.id}
                        type={type}
                        address={collectionTypePath(place, collection.id, type.id)}
                    />
                ))
            )}
        </PlaceLayout>
    );
}

/** The number of items of a type, with its last ones added. */
function TypeOverview({ type, address }: { type: CollectionType; address: string }) {
    const t = useTranslate();
    const added = useAddedDate();
    const [adding, setAdding] = useState(false);

    return (
        <section
            aria-label={type.plural}
            className="grid overflow-hidden rounded-xl bg-card ring-1 ring-foreground/10 md:grid-cols-[12rem_minmax(0,1fr)]"
        >
            <div className="flex flex-col border-b bg-muted/50 pb-4 md:border-r md:border-b-0">
                <TypeCount href={address} type={type} count={type.count} className="focus-visible:ring-inset" />
                <Button
                    variant="outline"
                    className="mx-4"
                    aria-label={t('Add: :name', { name: type.name })}
                    onClick={() => setAdding(true)}
                >
                    <PlusIcon data-icon="inline-start" />
                    {t('Add')}
                </Button>
            </div>
            {type.newest.length === 0 ? (
                <p className="p-4 text-muted-foreground">{t('Nothing here yet')}</p>
            ) : (
                <ul aria-label={t('Last items added: :type', { type: type.plural })} className="divide-y">
                    {type.newest.map((item) => (
                        <li key={item.id} className="flex">
                            <ItemRow item={item} icon={type.icon} href={`${address}/items/${item.id}`}>
                                <time dateTime={item.addedAt} className="shrink-0 text-sm text-muted-foreground">
                                    {added(item.addedAt)}
                                </time>
                            </ItemRow>
                        </li>
                    ))}
                </ul>
            )}
            <ItemDialog open={adding} onOpenChange={setAdding} address={`${address}/items`} type={type} />
        </section>
    );
}
