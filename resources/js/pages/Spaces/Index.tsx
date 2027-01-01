import { LayoutGridIcon } from 'lucide-react';

import { PlaceLayout } from '@/layouts/place-layout';
import type { Place } from '@/types/place';

interface Props {
    place: Place;
}

export default function Index({ place }: Props) {
    return (
        <PlaceLayout place={place}>
            <h1 className="text-2xl font-semibold">Spaces</h1>
            <div className="flex flex-col items-center gap-4 rounded-xl border border-dashed px-6 py-16 text-center">
                <div className="flex size-10 items-center justify-center rounded-lg bg-muted">
                    <LayoutGridIcon className="size-5 text-muted-foreground" />
                </div>
                <h2 className="font-medium">No spaces yet</h2>
            </div>
        </PlaceLayout>
    );
}
