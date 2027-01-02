import { Link } from '@inertiajs/react';
import { LibraryIcon, PlusIcon, ShapesIcon } from 'lucide-react';

import { CatalogueStart } from '@/components/catalogue-start';
import { acceptedTypes, type Collection, CollectionDialog } from '@/components/collection-dialog';
import { CollectionLink } from '@/components/collection-link';
import { Details } from '@/components/details';
import { EmptyState } from '@/components/empty-state';
import { SetupDialog } from '@/components/setup-dialog';
import { TypeCount } from '@/components/type-count';
import { Button, buttonVariants } from '@/components/ui/button';
import { PlaceLayout } from '@/layouts/place-layout';
import { totalOf, useItemCount } from '@/lib/item-counts';
import { useTranslate } from '@/lib/translate';
import { collectionTypePath, roleLabels } from '@/types/place';
import type { Place, Role, Setup, TypeLink } from '@/types/place';

interface Props {
    place: Place;
    /** Only in the admin, like `email` and `role`. */
    address?: string;
    email?: string;
    role?: Role;
    /** Only in a space, like `collections`. */
    types?: TypeLink[];
    collections?: Collection[];
    /** Only at the first sign-in in the place. */
    setup?: Setup;
}

export default function Show({ place, address, email, role, types, collections, setup }: Props) {
    const t = useTranslate();
    // The others lead nowhere, as in the menu.
    const shown = collections?.filter((collection) => collection.typeIds.length > 0) ?? [];

    return (
        <PlaceLayout place={place}>
            {types && collections && types.length === 0 ? (
                <CatalogueStart place={place} collections={collections} />
            ) : (
                <h1 className="text-2xl font-semibold">{t(place.isSpace ? 'Home' : 'Omnia Atrium')}</h1>
            )}
            {address && email && role && (
                <Details
                    items={[
                        { label: t('Address'), value: address },
                        { label: t('Signed in as'), value: `${email} (${t(roleLabels[role])})` },
                    ]}
                />
            )}
            {types && types.length > 0 && collections?.length === 0 && (
                <EmptyState
                    icon={LibraryIcon}
                    title={t('No collections')}
                    description={t('You need one to add items.')}
                >
                    <CollectionDialog address={`${place.path}/collections`} types={types} first trigger={<Button />}>
                        <PlusIcon data-icon="inline-start" />
                        {t('New collection')}
                    </CollectionDialog>
                </EmptyState>
            )}
            {types && types.length > 0 && collections && collections.length > 0 && shown.length === 0 && (
                <EmptyState
                    icon={ShapesIcon}
                    title={t('Your collections have no type')}
                    description={t('Choose their types on the “Collections” page to add items.')}
                >
                    <Link href={`${place.path}/collections`} className={buttonVariants()}>
                        {t('Open Collections')}
                    </Link>
                </EmptyState>
            )}
            {types &&
                shown.map((collection) => (
                    <CollectionOverview key={collection.id} place={place} collection={collection} types={types} />
                ))}
            {setup && <SetupDialog place={place} setup={setup} />}
        </PlaceLayout>
    );
}

/** A collection, with the number of items of each of its types. */
function CollectionOverview({
    place,
    collection,
    types,
}: {
    place: Place;
    collection: Collection;
    /** All those of the space, in order. */
    types: TypeLink[];
}) {
    const { counted } = useItemCount();

    return (
        <section className="flex flex-col gap-3">
            <div className="flex items-baseline justify-between gap-4">
                <h2 className="min-w-0 text-lg font-semibold wrap-anywhere">
                    <CollectionLink place={place} collection={collection} />
                </h2>
                <span className="shrink-0 text-sm text-muted-foreground">
                    {counted(totalOf(collection.itemCounts))}
                </span>
            </div>
            <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
                {acceptedTypes(types, collection).map((type) => (
                    <li key={type.id} className="flex min-w-0">
                        <TypeCount
                            href={collectionTypePath(place, collection.id, type.id)}
                            type={type}
                            count={collection.itemCounts[type.id] ?? 0}
                            className="w-full justify-between bg-card ring-1 ring-foreground/10"
                        />
                    </li>
                ))}
            </ul>
        </section>
    );
}
