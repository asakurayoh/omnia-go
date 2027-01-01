import { Details } from '@/components/details';
import { PlaceLayout } from '@/layouts/place-layout';
import type { Place } from '@/types/place';

interface Props {
    place: Place;
    address: string;
    email: string;
    role: string;
}

export default function Show({ place, address, email, role }: Props) {
    return (
        <PlaceLayout place={place}>
            <h1 className="text-2xl font-semibold wrap-anywhere">{place.name}</h1>
            <Details
                items={[
                    { label: 'Address', value: address },
                    { label: 'Signed in as', value: `${email} (${role.toLowerCase()})` },
                ]}
            />
        </PlaceLayout>
    );
}
