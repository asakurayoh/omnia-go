import { EmptyState } from '@/components/empty-state';
import { PlaceLayout } from '@/layouts/place-layout';
import { useTranslate } from '@/lib/translate';
import { typeIcon } from '@/lib/type-icons';
import type { Place } from '@/types/place';

interface Props {
    place: Place;
    collection: { name: string };
    type: { plural: string; icon: string };
}

export default function Show({ place, collection, type }: Props) {
    const t = useTranslate();

    return (
        <PlaceLayout place={place}>
            <div className="flex min-w-0 flex-col wrap-anywhere">
                <p className="text-sm text-muted-foreground">{collection.name}</p>
                <h1 className="text-2xl font-semibold">{type.plural}</h1>
            </div>
            <EmptyState icon={typeIcon(type.icon)} title={t('Nothing here yet')} />
        </PlaceLayout>
    );
}
