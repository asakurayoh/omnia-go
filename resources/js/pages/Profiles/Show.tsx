import { BackLink } from '@/components/back-link';
import { Card, CardContent } from '@/components/ui/card';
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
            <div className="flex flex-col items-start gap-2">
                <BackLink href={place.path}>{place.label}</BackLink>
                <h1 className="text-2xl font-semibold">Profile</h1>
            </div>
            <Card>
                <CardContent>
                    <dl className="grid gap-4 sm:grid-cols-[10rem_1fr]">
                        <dt className="text-muted-foreground">Email</dt>
                        <dd className="-mt-3 font-medium break-all sm:mt-0">{email}</dd>
                        <dt className="text-muted-foreground">Role</dt>
                        <dd className="-mt-3 font-medium sm:mt-0">{role}</dd>
                    </dl>
                </CardContent>
            </Card>
        </PlaceLayout>
    );
}
