import { Link } from '@inertiajs/react';
import { ExternalLinkIcon, LayoutGridIcon, PlusIcon, Trash2Icon } from 'lucide-react';

import { DeleteSpaceDialog } from '@/components/delete-space-dialog';
import { FlashToaster } from '@/components/flash-toaster';
import { Button, buttonVariants } from '@/components/ui/button';
import { PlaceLayout } from '@/layouts/place-layout';
import { cardList } from '@/lib/styles';
import { type Text, useTranslate } from '@/lib/translate';
import { cn } from '@/lib/utils';
import { type Place, spacesPath } from '@/types/place';

const accessLabels = { internal: 'Internal', subdomain: 'Subdomain', domain: 'Domain' } satisfies Record<string, Text>;

interface Space {
    id: number;
    name: string;
    access: keyof typeof accessLabels;
    address: string;
    /** Opens an internal space. It is empty for the others. */
    path: string;
    owner: string;
}

interface Props {
    place: Place;
    spaces: Space[];
    csrfToken: string;
}

export default function Index({ place, spaces, csrfToken }: Props) {
    const t = useTranslate();
    const newSpace = (
        <Link href={`${spacesPath(place)}/create`} className={buttonVariants()}>
            <PlusIcon data-icon="inline-start" />
            {t('New space')}
        </Link>
    );

    return (
        <>
            <PlaceLayout place={place}>
                <div className="flex items-center justify-between gap-4">
                    <h1 className="text-2xl font-semibold">{t('Spaces')}</h1>
                    {spaces.length > 0 && newSpace}
                </div>
                {spaces.length === 0 ? (
                    <div className="flex flex-col items-center gap-4 rounded-xl border border-dashed px-6 py-16 text-center">
                        <div className="flex size-10 items-center justify-center rounded-lg bg-muted">
                            <LayoutGridIcon className="size-5 text-muted-foreground" />
                        </div>
                        <div className="flex flex-col gap-1">
                            <h2 className="font-medium">{t('No spaces yet')}</h2>
                            <p className="text-sm text-muted-foreground">{t('Create the first one to get started.')}</p>
                        </div>
                        {newSpace}
                    </div>
                ) : (
                    <ul className={cardList}>
                        {spaces.map((space) => (
                            <li key={space.id} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center">
                                <div className="flex min-w-0 flex-1 flex-col gap-1">
                                    <div className="flex items-center gap-2">
                                        <span className="min-w-0 font-medium wrap-anywhere">{space.name}</span>
                                        <span className="shrink-0 rounded-md bg-muted px-1.5 py-0.5 text-xs text-muted-foreground">
                                            {t(accessLabels[space.access])}
                                        </span>
                                    </div>
                                    <span className="truncate text-sm">
                                        {space.address.replace(/^https?:\/\//, '')}
                                    </span>
                                    <span className="truncate text-sm text-muted-foreground">
                                        {t('Owner: :owner', { owner: space.owner })}
                                    </span>
                                </div>
                                <div className="flex items-center gap-2">
                                    <OpenSpace
                                        space={space}
                                        action={`${spacesPath(place)}/${space.id}/sign-in-links`}
                                        csrfToken={csrfToken}
                                    />
                                    <DeleteSpaceDialog
                                        id={space.id}
                                        name={space.name}
                                        action={`${spacesPath(place)}/${space.id}`}
                                        trigger={
                                            <Button
                                                variant="ghost"
                                                size="icon"
                                                aria-label={t('Delete :name', { name: space.name })}
                                            />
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

function OpenSpace({ space, action, csrfToken }: { space: Space; action: string; csrfToken: string }) {
    const t = useTranslate();
    const label = t('Open :name', { name: space.name });
    const content = (
        <>
            {t('Open')}
            <ExternalLinkIcon data-icon="inline-end" />
        </>
    );

    if (space.path) {
        return (
            <a
                href={space.path}
                target="_blank"
                aria-label={label}
                className={cn(buttonVariants({ variant: 'outline' }))}
            >
                {content}
            </a>
        );
    }

    // Not a form of Inertia, which can't follow the redirect to another host, nor should see its link.
    return (
        <form action={action} method="post" target="_blank" rel="noopener" className="flex">
            <input type="hidden" name="_token" value={csrfToken} />
            <Button type="submit" variant="outline" aria-label={label}>
                {content}
            </Button>
        </form>
    );
}
