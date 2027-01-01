import { Details } from '@/components/details';
import { SetupDialog } from '@/components/setup-dialog';
import { PlaceLayout } from '@/layouts/place-layout';
import { useTranslate } from '@/lib/translate';
import { roleLabels } from '@/types/place';
import type { Place, Role, Setup } from '@/types/place';

interface Props {
    place: Place;
    address: string;
    email: string;
    role: Role;
    /** Only at the first sign-in in the place. */
    setup?: Setup;
}

export default function Show({ place, address, email, role, setup }: Props) {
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
            {setup && <SetupDialog place={place} setup={setup} />}
        </PlaceLayout>
    );
}
