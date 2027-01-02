import { LibraryIcon, PlusIcon } from 'lucide-react';

import { CatalogueStart } from '@/components/catalogue-start';
import { type Collection, CollectionDialog } from '@/components/collection-dialog';
import { Details } from '@/components/details';
import { EmptyState } from '@/components/empty-state';
import { SetupDialog } from '@/components/setup-dialog';
import { Button } from '@/components/ui/button';
import { PlaceLayout } from '@/layouts/place-layout';
import { useTranslate } from '@/lib/translate';
import { roleLabels } from '@/types/place';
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
            {setup && <SetupDialog place={place} setup={setup} />}
        </PlaceLayout>
    );
}
