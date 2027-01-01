import { Link } from '@inertiajs/react';
import { ExternalLinkIcon, LayoutGridIcon, PlusIcon, Trash2Icon } from 'lucide-react';

import { DeleteSpaceDialog } from '@/components/delete-space-dialog';
import { FlashToaster } from '@/components/flash-toaster';
import { Button, buttonVariants } from '@/components/ui/button';
import { PlaceLayout } from '@/layouts/place-layout';
import { cn } from '@/lib/utils';
import type { Place } from '@/types/place';

const accessLabels = { internal: 'Internal', subdomain: 'Subdomain', domain: 'Domain' };

interface Space {
    id: number;
    name: string;
    access: keyof typeof accessLabels;
    address: string;
    link: string;
    owner: string;
}

interface Props {
    place: Place;
    spaces: Space[];
}

export default function Index({ place, spaces }: Props) {
    const newSpace = (
        <Link href={`${place.path}/spaces/create`} className={buttonVariants()}>
            <PlusIcon data-icon="inline-start" />
            New space
        </Link>
    );

    return (
        <>
            <PlaceLayout place={place}>
                <div className="flex items-center justify-between gap-4">
                    <h1 className="text-2xl font-semibold">Spaces</h1>
                    {spaces.length > 0 && newSpace}
                </div>
                {spaces.length === 0 ? (
                    <div className="flex flex-col items-center gap-4 rounded-xl border border-dashed px-6 py-16 text-center">
                        <div className="flex size-10 items-center justify-center rounded-lg bg-muted">
                            <LayoutGridIcon className="size-5 text-muted-foreground" />
                        </div>
                        <div className="flex flex-col gap-1">
                            <h2 className="font-medium">No spaces yet</h2>
                            <p className="text-sm text-muted-foreground">Create the first one to get started.</p>
                        </div>
                        {newSpace}
                    </div>
                ) : (
                    <ul className="divide-y rounded-xl bg-card ring-1 ring-foreground/10">
                        {spaces.map((space) => (
                            <li key={space.id} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center">
                                <div className="flex min-w-0 flex-1 flex-col gap-1">
                                    <div className="flex items-center gap-2">
                                        <span className="min-w-0 font-medium wrap-anywhere">{space.name}</span>
                                        <span className="shrink-0 rounded-md bg-muted px-1.5 py-0.5 text-xs text-muted-foreground">
                                            {accessLabels[space.access]}
                                        </span>
                                    </div>
                                    <span className="truncate text-sm">
                                        {space.address.replace(/^https?:\/\//, '')}
                                    </span>
                                    <span className="truncate text-sm text-muted-foreground">Owner: {space.owner}</span>
                                </div>
                                <div className="flex items-center gap-2">
                                    <a
                                        href={space.link}
                                        target="_blank"
                                        aria-label={`Open ${space.name}`}
                                        className={cn(buttonVariants({ variant: 'outline' }))}
                                    >
                                        Open
                                        <ExternalLinkIcon data-icon="inline-end" />
                                    </a>
                                    <DeleteSpaceDialog
                                        id={space.id}
                                        name={space.name}
                                        action={`${place.path}/spaces/${space.id}`}
                                        trigger={
                                            <Button variant="ghost" size="icon" aria-label={`Delete ${space.name}`} />
                                        }
                                    >
                                        <Trash2Icon />
                                    </DeleteSpaceDialog>
                                </div>
                            </li>
                        ))}
                    </ul>
                )}
            </PlaceLayout>
            <FlashToaster />
        </>
    );
}
