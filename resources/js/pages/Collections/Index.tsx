import { router } from '@inertiajs/react';
import { LibraryIcon, PencilIcon, PlusIcon, Trash2Icon } from 'lucide-react';
import { useState } from 'react';

import { type Collection, CollectionDialog, type ItemType } from '@/components/collection-dialog';
import { ConfirmDialog } from '@/components/confirm-dialog';
import { SortableList } from '@/components/sortable-list';
import { Button } from '@/components/ui/button';
import { PlaceLayout } from '@/layouts/place-layout';
import { cardList } from '@/lib/styles';
import { toast } from '@/lib/toast';
import { useTranslate } from '@/lib/translate';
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
                <div className="flex flex-col items-center gap-4 rounded-xl border border-dashed px-6 py-16 text-center">
                    <div className="flex size-10 items-center justify-center rounded-lg bg-muted">
                        <LibraryIcon className="size-5 text-muted-foreground" />
                    </div>
                    <div className="flex flex-col gap-1">
                        <h2 className="font-medium">{t('No collections')}</h2>
                        <p className="text-sm text-muted-foreground">{t('You need one to add items.')}</p>
                    </div>
                </div>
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
                                <DeleteCollection address={address} collection={collection} />
                            </>
                        )}
                    </SortableList>
                </>
            )}
        </PlaceLayout>
    );
}

/** The collections in the order to show, and the function that saves a new one. */
function useOrder(saved: Collection[], address: string) {
    const t = useTranslate();
    const [chosen, setChosen] = useState<Collection[]>();

    function reorder(next: Collection[]) {
        const failed = () => {
            toast.error(t('The new order could not be saved.'));

            // Nothing else to show: the toast says it.
            return false;
        };

        setChosen(next);
        router.put(
            address,
            { ids: next.map((collection) => collection.id) },
            {
                preserveScroll: true,
                onError: failed,
                onHttpException: failed,
                onNetworkError: failed,
                // Back to the order of the server, unless a later choice is being saved.
                onFinish: () => setChosen((current) => (current === next ? undefined : current)),
            },
        );
    }

    return [chosen ?? saved, reorder] as const;
}

function DeleteCollection({ address, collection }: { address: string; collection: Collection }) {
    const t = useTranslate();
    const [open, setOpen] = useState(false);
    const [processing, setProcessing] = useState(false);

    return (
        <ConfirmDialog
            open={open}
            onOpenChange={setOpen}
            trigger={<Button variant="ghost" size="icon" aria-label={t('Delete :name', { name: collection.name })} />}
            title={t('Delete :name?', { name: collection.name })}
            description={t('Its types stay in your space.')}
            confirm={t('Delete')}
            processing={processing}
            onConfirm={() =>
                router.delete(`${address}/${collection.id}`, {
                    preserveScroll: true,
                    onStart: () => setProcessing(true),
                    onFinish: () => setProcessing(false),
                })
            }
        >
            <Trash2Icon />
        </ConfirmDialog>
    );
}
