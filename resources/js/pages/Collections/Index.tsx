import { LibraryIcon, PencilIcon, PlusIcon } from 'lucide-react';

import { type Collection, CollectionDialog, type ItemType } from '@/components/collection-dialog';
import { DeleteButton } from '@/components/delete-button';
import { EmptyState } from '@/components/empty-state';
import { SortableList } from '@/components/sortable-list';
import { Button } from '@/components/ui/button';
import { PlaceLayout } from '@/layouts/place-layout';
import { cardList } from '@/lib/styles';
import { useTranslate } from '@/lib/translate';
import { useOrder } from '@/lib/use-order';
import type { Place } from '@/types/place';

interface Props {
    place: Place;
    types: ItemType[];
    collections: Collection[];
}

export default function Index({ place, types, collections }: Props) {
    const t = useTranslate();
    const address = `${place.path}/collections`;
    const [shown, reorder] = useOrder(collections, `${place.path}/collection-order`);

    return (
        <PlaceLayout place={place}>
            <div className="flex flex-wrap items-center justify-between gap-4">
                <h1 className="text-2xl font-semibold">{t('Collections')}</h1>
                {/* A collection needs a type. */}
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
                                    <span className="font-medium wrap-anywhere">{collection.name}</span>
                                    <span className="text-sm wrap-anywhere text-muted-foreground">
                                        {types
                                            .filter((type) => collection.typeIds.includes(type.id))
                                            .map((type) => type.plural)
                                            .join(', ') || t('No types')}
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
                                    description={t('Its types stay in your space.')}
                                />
                            </>
                        )}
                    </SortableList>
                </>
            )}
        </PlaceLayout>
    );
}
