import { Details } from '@/components/details';
import { PlaceLayout } from '@/layouts/place-layout';
import { useTranslate } from '@/lib/translate';
import { roleLabels } from '@/types/place';
import type { Place, Role } from '@/types/place';

interface Props {
    place: Place;
    address: string;
    email: string;
    role: Role;
}

export default function Show({ place, address, email, role }: Props) {
    const t = useTranslate();

    return (
        <PlaceLayout place={place}>
            <h1 className="text-2xl font-semibold wrap-anywhere">{place.name}</h1>
            <Details
                items={[
                    { label: t('Address'), value: address },
                    { label: t('Signed in as'), value: `${email} (${t(roleLabels[role]).toLowerCase()})` },
                ]}
            />
        </PlaceLayout>
    );
}
