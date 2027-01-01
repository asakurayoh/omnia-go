import { Details } from '@/components/details';
import { PlaceLayout } from '@/layouts/place-layout';
import type { Place } from '@/types/place';

interface Props {
    place: Place;
    email: string;
    role: string;
}

export default function Show({ place, email, role }: Props) {
    return (
        <PlaceLayout place={place}>
            <h1 className="text-2xl font-semibold">Profile</h1>
            <Details
                items={[
                    { label: 'Email', value: email },
                    { label: 'Role', value: role },
                ]}
            />
        </PlaceLayout>
    );
}
