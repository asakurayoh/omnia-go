import { InfiniteScroll, Link } from '@inertiajs/react';
import { LayoutGridIcon, ListIcon, PlusIcon } from 'lucide-react';
import { useState } from 'react';

import { EmptyState } from '@/components/empty-state';
import { ItemDialog } from '@/components/item-dialog';
import { ItemName, type ItemNameText } from '@/components/item-name';
import { ItemThumbnail } from '@/components/item-thumbnail';
import type { Field } from '@/components/type-editor/draft';
import { Button } from '@/components/ui/button';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { PlaceLayout } from '@/layouts/place-layout';
import { cardList, segment } from '@/lib/styles';
import { type Text, useTranslate } from '@/lib/translate';
import { typeIcon } from '@/lib/type-icons';
import { type ItemDisplay, useItemDisplay } from '@/lib/use-item-display';
import { cn } from '@/lib/utils';
import { collectionTypePath, type Place } from '@/types/place';

interface Props {
    place: Place;
    collection: { id: number; name: string };
    type: {
        id: number;
        name: string;
        plural: string;
        icon: string;
        definition: { image_label: string; fields: Field[] };
    };
    /** Those loaded so far, the last one added first. */
    items: { data: (ItemNameText & { id: number; thumbnail: string })[] };
}

const displays: { value: ItemDisplay; label: Text; Icon: typeof ListIcon }[] = [
    { value: 'list', label: 'List', Icon: ListIcon },
    { value: 'grid', label: 'Grid', Icon: LayoutGridIcon },
];

export default function Show({ place, collection, type, items }: Props) {
    const t = useTranslate();
    const [display, setDisplay] = useItemDisplay(type.id);
    const [adding, setAdding] = useState(false);
    const [answers, setAnswers] = useState(0);
    const empty = items.data.length === 0;
    const grid = display === 'grid';
    const itemsAddress = `${collectionTypePath(place, collection.id, type.id)}/items`;

    return (
        <PlaceLayout place={place}>
            <div className="flex flex-wrap items-center justify-between gap-4">
                <div className="flex min-w-0 flex-col wrap-anywhere">
                    <p className="text-sm text-muted-foreground">{collection.name}</p>
                    <h1 className="text-2xl font-semibold">{type.plural}</h1>
                </div>
                {!empty && (
                    <div className="flex items-center gap-2">
                        <ToggleGroup
                            aria-label={t('Display')}
                            size="sm"
                            spacing={0.5}
                            className="bg-muted p-0.5"
                            value={[display]}
                            // A click on the chosen segment empties the group, which changes nothing.
                            onValueChange={([next]) => next && setDisplay(next as ItemDisplay)}
                        >
                            {displays.map(({ value, label, Icon }) => (
                                <ToggleGroupItem
                                    key={value}
                                    value={value}
                                    aria-label={t(label)}
                                    title={t(label)}
                                    className={segment}
                                >
                                    <Icon />
                                </ToggleGroupItem>
                            ))}
                        </ToggleGroup>
                        <Button onClick={() => setAdding(true)}>
                            <PlusIcon data-icon="inline-start" />
                            {t('Add')}
                        </Button>
                    </div>
                )}
            </div>
            {empty ? (
                <EmptyState
                    icon={typeIcon(type.icon)}
                    title={t('Nothing here yet')}
                    description={t('Add a first item to begin.')}
                >
                    <Button
                        className="h-auto min-h-8 max-w-full py-1 wrap-anywhere whitespace-normal"
                        onClick={() => setAdding(true)}
                    >
                        <PlusIcon data-icon="inline-start" />
                        {t('Add: :name', { name: type.name })}
                    </Button>
                </EmptyState>
            ) : (
                <div>
                    {/* A new key forgets the pages loaded so far, which the answer to an addition replaces. */}
                    <InfiniteScroll
                        key={answers}
                        data="items"
                        as="ul"
                        onlyNext
                        preserveUrl
                        className={grid ? 'grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4' : cardList}
                        loading={
                            <p role="status" className="py-4 text-center text-sm text-muted-foreground">
                                {t('Loading…')}
                            </p>
                        }
                    >
                        {items.data.map((item) => (
                            <li
                                key={item.id}
                                className={grid ? 'flex min-w-0 rounded-xl bg-card ring-1 ring-foreground/10' : 'flex'}
                            >
                                <Link
                                    href={`${itemsAddress}/${item.id}`}
                                    className={cn(
                                        'group flex w-full min-w-0 outline-none focus-visible:ring-3 focus-visible:ring-ring/50',
                                        grid
                                            ? 'flex-col gap-2 rounded-xl p-2'
                                            : 'items-center gap-3 rounded-lg px-4 py-3 focus-visible:ring-inset',
                                    )}
                                >
                                    <ItemThumbnail
                                        icon={type.icon}
                                        src={item.thumbnail}
                                        className={grid ? 'aspect-4/3 w-full' : 'size-10'}
                                    />
                                    <ItemName name={item} />
                                </Link>
                            </li>
                        ))}
                    </InfiniteScroll>
                </div>
            )}
            {/* Outside the two states, so that it stays open when the list stops being empty. */}
            <ItemDialog
                open={adding}
                onOpenChange={setAdding}
                address={itemsAddress}
                type={type}
                onAnswered={() => setAnswers((count) => count + 1)}
            />
        </PlaceLayout>
    );
}
