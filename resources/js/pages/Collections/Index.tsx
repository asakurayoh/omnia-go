import { Link } from '@inertiajs/react';
import { LibraryIcon, PencilIcon, PlusIcon } from 'lucide-react';

import { CatalogueStart } from '@/components/catalogue-start';
import { type Collection, CollectionDialog } from '@/components/collection-dialog';
import { DeleteButton } from '@/components/delete-button';
import { EmptyState } from '@/components/empty-state';
import { SortableList } from '@/components/sortable-list';
import { Button } from '@/components/ui/button';
import { PlaceLayout } from '@/layouts/place-layout';
import { totalOf, useItemCount } from '@/lib/item-counts';
import { cardList } from '@/lib/styles';
import { useTranslate } from '@/lib/translate';
import { useOrder } from '@/lib/use-order';
import { collectionPath, type Place, type TypeLink } from '@/types/place';

interface Props {
    place: Place;
    types: TypeLink[];
    collections: Collection[];
}

export default function Index({ place, types, collections }: Props) {
    const t = useTranslate();
    const { counted, formatted } = useItemCount();
    const address = `${place.path}/collections`;
    const [shown, reorder] = useOrder(collections, `${place.path}/collection-order`);

    function deletionOf(collection: Collection) {
        const count = totalOf(collection.itemCounts);
        const items =
            count === 0
                ? t('The collection is empty.')
                : count === 1
                  ? t('1 item will be deleted with the collection.')
                  : t(':count items will be deleted with the collection.', { count: formatted(count) });

        return collection.typeIds.length ? `${items} ${t('Its types stay in your space.')}` : items;
    }

    if (types.length === 0 && collections.length === 0) {
        return (
            <PlaceLayout place={place}>
                <CatalogueStart place={place} collections={collections} />
            </PlaceLayout>
        );
    }

    return (
        <PlaceLayout place={place}>
            <div className="flex flex-wrap items-center justify-between gap-4">
                <h1 className="text-2xl font-semibold">{t('Collections')}</h1>
                {/* People start a space with a type, not with a collection. */}
                {types.length > 0 && (
                    <CollectionDialog
                        address={address}
                        types={types}
                        first={collections.length === 0}
                        trigger={<Button />}
                    >
                        <PlusIcon data-icon="inline-start" />
                        {t('New collection')}
                    </CollectionDialog>
                )}
            </div>
            {shown.length === 0 ? (
                <EmptyState
                    icon={LibraryIcon}
                    title={t('No collections')}
                    description={t('You need one to add items.')}
                />
            ) : (
                <>
                    {shown.length > 1 && (
                        <p className="text-sm text-muted-foreground">
                            {t('Drag the collections to change their order in the menu and on the home page.')}
                        </p>
                    )}
                    <SortableList
                        items={shown}
                        label={(collection) => collection.name}
                        onReorder={reorder}
                        className={cardList}
                    >
                        {(collection) => (
                            <>
                                <div className="flex min-w-0 flex-1 flex-col gap-1">
                                    <Link
                                        href={collectionPath(place, collection.id)}
                                        className="self-start rounded-sm font-medium wrap-anywhere outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50"
                                    >
                                        {collection.name}
                                    </Link>
                                    <span className="text-sm wrap-anywhere text-muted-foreground">
                                        {types
                                            .filter((type) => collection.typeIds.includes(type.id))
                                            .map((type) => type.plural)
                                            .join(', ') || t('No types')}
                                        {' · '}
                                        {counted(totalOf(collection.itemCounts))}
                                    </span>
                                </div>
                                <CollectionDialog
                                    address={address}
                                    types={types}
                                    collection={collection}
                                    trigger={
                                        <Button
                                            variant="ghost"
                                            size="icon"
                                            aria-label={t('Edit :name', { name: collection.name })}
                                        />
                                    }
                                >
                                    <PencilIcon />
                                </CollectionDialog>
                                <DeleteButton
                                    address={`${address}/${collection.id}`}
                                    name={collection.name}
                                    title={t('Delete :name?', { name: collection.name })}
                                    description={deletionOf(collection)}
                                />
                            </>
                        )}
                    </SortableList>
                </>
            )}
        </PlaceLayout>
    );
}
