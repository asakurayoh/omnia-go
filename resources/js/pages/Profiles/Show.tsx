import { BackLink } from '@/components/back-link';
import { Details } from '@/components/details';
import { PlaceLayout } from '@/layouts/place-layout';
import { homePath, type Place } from '@/types/place';

interface Props {
    place: Place;
    email: string;
    role: string;
}

export default function Show({ place, email, role }: Props) {
    return (
        <PlaceLayout place={place}>
            <div className="flex flex-col items-start gap-2">
                <BackLink href={homePath(place)}>{place.label}</BackLink>
                <h1 className="text-2xl font-semibold">Profile</h1>
            </div>
            <Details
                items={[
                    { label: 'Email', value: email },
                    { label: 'Role', value: role },
                ]}
            />
        </PlaceLayout>
    );
}
