import { PencilIcon } from 'lucide-react';
import { useState } from 'react';

import { BackLink } from '@/components/back-link';
import { DeleteButton } from '@/components/delete-button';
import { ItemDialog } from '@/components/item-dialog';
import { type ItemNameText, NamePieces, plainTitle } from '@/components/item-name';
import { ItemThumbnail } from '@/components/item-thumbnail';
import type { Field, PageAreas, PageField } from '@/components/type-editor/draft';
import { Button } from '@/components/ui/button';
import { PlaceLayout } from '@/layouts/place-layout';
import { writtenValue } from '@/lib/item-values';
import { useLanguage, useTranslate } from '@/lib/translate';
import { cn } from '@/lib/utils';
import { collectionTypePath, type Place } from '@/types/place';

interface Props {
    place: Place;
    collection: { id: number };
    type: {
        id: number;
        name: string;
        plural: string;
        icon: string;
        definition: { image_label: string; fields: Field[]; page: PageAreas };
    };
    item: ItemNameText & {
        id: number;
        version: number;
        /** By the ID of the field. An empty field has none. */
        values: Record<string, string>;
        /** The address of the original of the main image, or empty. */
        image: string;
        /** The address of its small copy, or empty. */
        thumbnail: string;
    };
}

interface ShownField {
    field: Field;
    value: string;
    showLabel: boolean;
}

export default function Show({ place, collection, type, item }: Props) {
    const t = useTranslate();
    const [editing, setEditing] = useState(false);
    const list = collectionTypePath(place, collection.id, type.id);
    const address = `${list}/items/${item.id}`;
    const { fields, page } = type.definition;

    // A "yes or no" field always says which. The others only show when filled.
    function shownOf(area: PageField[]): ShownField[] {
        return area.flatMap(({ field_id, show_label }) => {
            const field = fields.find((field) => field.id === field_id);
            const value = item.values[field_id] ?? '';

            return field && (field.kind === 'boolean' || value) ? [{ field, value, showLabel: show_label }] : [];
        });
    }

    const wide = shownOf(page.wide);
    const narrow = shownOf(page.narrow);
    const full = shownOf(page.full);

    return (
        <PlaceLayout place={place}>
            <div className="flex flex-wrap items-center justify-between gap-4">
                <BackLink href={list}>{type.plural}</BackLink>
                <div className="flex items-center gap-2">
                    <Button variant="outline" onClick={() => setEditing(true)}>
                        <PencilIcon data-icon="inline-start" />
                        {t('Edit')}
                    </Button>
                    <DeleteButton address={address} title={t('Delete this item?')} description={plainTitle(item)} />
                </div>
            </div>
            <div className="grid items-start gap-7 lg:grid-cols-[14rem_minmax(0,1fr)]">
                <MainImage key={item.thumbnail} item={item} icon={type.icon} label={type.definition.image_label} />
                <div className="flex min-w-0 flex-col gap-6 wrap-anywhere">
                    <div className="flex flex-col gap-1">
                        <h1 className="text-2xl font-semibold">
                            <NamePieces pieces={item.title} />
                        </h1>
                        {item.subtitle.length > 0 && (
                            <p className="text-muted-foreground">
                                <NamePieces pieces={item.subtitle} />
                            </p>
                        )}
                    </div>
                    {(wide.length > 0 || narrow.length > 0) && (
                        <div className="flex flex-col gap-4 sm:flex-row sm:gap-6">
                            <Area fields={wide} className="sm:flex-[3]" />
                            <Area fields={narrow} className="sm:flex-[2]" />
                        </div>
                    )}
                    <Area fields={full} />
                </div>
            </div>
            <ItemDialog open={editing} onOpenChange={setEditing} address={address} item={item} type={type} />
        </PlaceLayout>
    );
}

/** The whole image of an item, which opens the original in a new tab, or the icon of its type. */
function MainImage({ item, icon, label }: { item: Props['item']; icon: string; label: string }) {
    const t = useTranslate();
    const [failed, setFailed] = useState(false);

    if (!item.image || failed) {
        return <ItemThumbnail icon={icon} className="aspect-square w-40 lg:w-full" />;
    }

    return (
        <a
            href={item.image}
            target="_blank"
            rel="noreferrer"
            aria-label={t('Open the image: :name', { name: label })}
            className="w-fit max-w-full rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        >
            <img
                src={item.thumbnail}
                alt=""
                onError={() => setFailed(true)}
                className="max-h-72 max-w-full rounded-lg lg:max-h-96"
            />
        </a>
    );
}

function Area({ fields, className }: { fields: ShownField[]; className?: string }) {
    const t = useTranslate();
    const language = useLanguage();

    if (fields.length === 0) {
        return null;
    }

    return (
        <dl className={cn('flex min-w-0 flex-col gap-4', className)}>
            {fields.map(({ field, value, showLabel }) => (
                <div key={field.id}>
                    <dt className={showLabel ? 'text-sm text-muted-foreground' : 'sr-only'}>{field.name}</dt>
                    <dd className={cn(field.kind === 'long_text' && 'whitespace-pre-line')}>
                        {field.kind === 'boolean'
                            ? t(value === 'true' ? 'Yes' : 'No')
                            : writtenValue(field.kind, value, language)}
                    </dd>
                </div>
            ))}
        </dl>
    );
}
