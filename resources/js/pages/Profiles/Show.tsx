import { Details } from '@/components/details';
import { PlaceLayout } from '@/layouts/place-layout';
import { useTranslate } from '@/lib/translate';
import { roleLabels } from '@/types/place';
import type { Place, Role } from '@/types/place';

interface Props {
    place: Place;
    email: string;
    role: Role;
}

export default function Show({ place, email, role }: Props) {
    const t = useTranslate();

    return (
        <PlaceLayout place={place}>
            <h1 className="text-2xl font-semibold">{t('Profile')}</h1>
            <Details
                items={[
                    { label: t('Email'), value: email },
                    { label: t('Role'), value: t(roleLabels[role]) },
                ]}
            />
        </PlaceLayout>
    );
}
