import { PencilIcon, PlusIcon, ShapesIcon } from 'lucide-react';
import { useState } from 'react';

import { CatalogueStart } from '@/components/catalogue-start';
import { DeleteButton } from '@/components/delete-button';
import { EmptyState } from '@/components/empty-state';
import { SortableList } from '@/components/sortable-list';
import type { ListedCollection, ListedType } from '@/components/type-editor/draft';
import { TypeEditorDialog } from '@/components/type-editor/type-editor-dialog';
import { Button } from '@/components/ui/button';
import { PlaceLayout } from '@/layouts/place-layout';
import { totalOf, useItemCount } from '@/lib/item-counts';
import { cardList } from '@/lib/styles';
import { useTranslate } from '@/lib/translate';
import { typeIcon } from '@/lib/type-icons';
import { useOrder } from '@/lib/use-order';
import type { Place } from '@/types/place';

interface Props {
    place: Place;
    types: ListedType[];
    collections: ListedCollection[];
}

/** The last step of the editor. */
const collectionsStep = 4;

export default function Index({ place, types, collections }: Props) {
    const t = useTranslate();
    const { counted, formatted } = useItemCount();
    const address = `${place.path}/item-types`;
    const [shown, reorder] = useOrder(types, `${place.path}/item-type-order`);
    const [open, setOpen] = useState(false);
    // Kept while the dialog closes.
    const [edited, setEdited] = useState<{ id?: number; step: number }>({ step: 0 });

    function edit(id?: number, step = 0) {
        setEdited({ id, step });
        setOpen(true);
    }

    if (types.length === 0 && collections.length === 0) {
        return (
            <PlaceLayout place={place}>
                <CatalogueStart place={place} collections={collections} />
            </PlaceLayout>
        );
    }

    const newType = (
        <Button onClick={() => edit()}>
            <PlusIcon data-icon="inline-start" />
            {t('New type')}
        </Button>
    );

    return (
        <PlaceLayout place={place}>
            <div className="flex flex-wrap items-center justify-between gap-4">
                <h1 className="text-2xl font-semibold">{t('Item types')}</h1>
                {shown.length > 0 && newType}
            </div>
            {shown.length > 1 && (
                <p className="text-sm text-muted-foreground">
                    {t('Drag the types to change their order. The order is the same in every collection.')}
                </p>
            )}
            {shown.length === 0 ? (
                <EmptyState
                    icon={ShapesIcon}
                    title={t('No item types')}
                    description={t('A type describes what you want to catalogue, such as books.')}
                >
                    {newType}
                </EmptyState>
            ) : (
                <SortableList items={shown} label={(type) => type.plural} onReorder={reorder} className={cardList}>
                    {(type) => {
                        const Icon = typeIcon(type.icon);
                        const names = collections
                            .filter((collection) => type.collectionIds.includes(collection.id))
                            .map((collection) => collection.name);
                        const count = type.definition.fields.length;
                        const items = totalOf(type.itemCounts);

                        return (
                            <>
                                <div className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
                                    <button
                                        type="button"
                                        onClick={() => edit(type.id)}
                                        className="group flex min-w-40 flex-1 items-center gap-3 rounded-md text-left outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
                                    >
                                        <Icon className="size-4 shrink-0 text-muted-foreground" />
                                        <span className="flex min-w-0 flex-col gap-1">
                                            <span className="font-medium wrap-anywhere group-hover:underline">
                                                {type.plural}
                                            </span>
                                            <span className="text-sm wrap-anywhere text-muted-foreground">
                                                {count === 1 ? t('1 field') : t(':count fields', { count })}
                                                {' · '}
                                                {names.length
                                                    ? t('in :collections', { collections: names.join(', ') })
                                                    : t('in no collection')}
                                                {' · '}
                                                {counted(items)}
                                            </span>
                                        </span>
                                    </button>
                                    {names.length === 0 && (
                                        <Button variant="outline" onClick={() => edit(type.id, collectionsStep)}>
                                            {t('Choose a collection')}
                                        </Button>
                                    )}
                                </div>
                                <Button
                                    variant="ghost"
                                    size="icon"
                                    aria-label={t('Edit :name', { name: type.name })}
                                    onClick={() => edit(type.id)}
                                >
                                    <PencilIcon />
                                </Button>
                                <DeleteButton
                                    address={`${address}/${type.id}`}
                                    name={type.name}
                                    blocked={items > 0}
                                    title={
                                        items
                                            ? t('“:name” is in use', { name: type.name })
                                            : t('Delete the type “:name”?', { name: type.name })
                                    }
                                    description={
                                        items === 0
                                            ? t('It will also be removed from the collections that accept it.')
                                            : items === 1
                                              ? t('1 item of this type remains. Delete it before you delete the type.')
                                              : t(
                                                    ':count items of this type remain. Delete them before you delete the type.',
                                                    { count: formatted(items) },
                                                )
                                    }
                                />
                            </>
                        );
                    }}
                </SortableList>
            )}
            <TypeEditorDialog
                open={open}
                onOpenChange={setOpen}
                address={address}
                type={types.find((type) => type.id === edited.id)}
                types={types}
                collections={collections}
                initialStep={edited.step}
            />
        </PlaceLayout>
    );
}
