import { Trash2Icon } from 'lucide-react';

import { BackLink } from '@/components/back-link';
import { DeleteSpaceDialog, deletionWarning } from '@/components/delete-space-dialog';
import { Button } from '@/components/ui/button';
import { PlaceLayout } from '@/layouts/place-layout';
import { homePath, type Place } from '@/types/place';

interface Props {
    place: Place;
    id: number;
}

export default function Edit({ place, id }: Props) {
    return (
        <PlaceLayout place={place}>
            <div className="flex flex-col items-start gap-2">
                <BackLink href={homePath(place)}>{place.label}</BackLink>
                <h1 className="text-2xl font-semibold">Settings</h1>
            </div>
            <section className="flex flex-col gap-3 border-t pt-6">
                <h2 className="text-lg font-medium">Delete the space</h2>
                <p className="text-sm text-muted-foreground">{deletionWarning}</p>
                <DeleteSpaceDialog
                    id={id}
                    name={place.name}
                    action={homePath(place)}
                    trigger={<Button variant="destructive" className="self-start" />}
                >
                    <Trash2Icon data-icon="inline-start" />
                    Delete this space
                </DeleteSpaceDialog>
            </section>
        </PlaceLayout>
    );
}
