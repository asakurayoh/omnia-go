import { router } from '@inertiajs/react';
import { Trash2Icon } from 'lucide-react';
import { useState } from 'react';

import { DeleteSpaceDialog, deletionWarning } from '@/components/delete-space-dialog';
import { LanguageControl } from '@/components/language-control';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { PlaceLayout } from '@/layouts/place-layout';
import { cardList } from '@/lib/styles';
import { type Language, useLanguage, useTranslate } from '@/lib/translate';
import { cn } from '@/lib/utils';
import { homePath, type Place } from '@/types/place';

interface Props {
    place: Place;
    /** The ID of the space. The admin has none. */
    id?: number;
    /** Whether the person owns the space. */
    canDelete?: boolean;
}

const deleteButton = 'shrink-0 self-start sm:self-center';

export default function Edit({ place, id, canDelete }: Props) {
    const t = useTranslate();

    return (
        <PlaceLayout place={place}>
            <h1 className="text-2xl font-semibold">{t('Settings')}</h1>
            <div className={cardList}>
                <LanguageSetting place={place} />
                {id !== undefined && (
                    <div className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
                        <div className="flex flex-col gap-1">
                            <h2 className="text-sm font-medium">{t('Delete the space')}</h2>
                            <p className="text-sm text-muted-foreground">{t(deletionWarning)}</p>
                        </div>
                        {canDelete ? (
                            <DeleteSpaceDialog
                                id={id}
                                name={place.name}
                                action={homePath(place)}
                                trigger={<Button variant="destructive" className={deleteButton} />}
                            >
                                <Trash2Icon data-icon="inline-start" />
                                {t('Delete the space')}
                            </DeleteSpaceDialog>
                        ) : (
                            <RefusedDeletion />
                        )}
                    </div>
                )}
            </div>
        </PlaceLayout>
    );
}

/** The button of a super admin in the space of someone else, which only says where to delete it. */
function RefusedDeletion() {
    const t = useTranslate();

    return (
        <Popover>
            {/* Not a tooltip, which touch screens never show. */}
            <PopoverTrigger
                openOnHover
                delay={100}
                render={
                    <Button
                        variant="destructive"
                        aria-disabled
                        className={cn(
                            deleteButton,
                            'cursor-not-allowed opacity-50 hover:bg-destructive/10 dark:hover:bg-destructive/20',
                        )}
                    />
                }
            >
                <Trash2Icon data-icon="inline-start" />
                {t('Delete the space')}
            </PopoverTrigger>
            <PopoverContent side="top" initialFocus={false}>
                {t('A super admin deletes a space from the list of spaces, in the admin.')}
            </PopoverContent>
        </Popover>
    );
}

/** The language of the place, saved as soon as it is chosen. */
function LanguageSetting({ place }: { place: Place }) {
    const t = useTranslate();
    const language = useLanguage();
    // What was just chosen, shown while the request runs.
    const [chosen, setChosen] = useState<Language>();
    const shown = chosen ?? language;

    function choose(next: Language) {
        if (next === shown) {
            return;
        }

        setChosen(next);
        router.put(
            `${place.path}/settings`,
            { language: next },
            {
                preserveScroll: true,
                // A later choice stays shown.
                onFinish: () => setChosen((current) => (current === next ? undefined : current)),
            },
        );
    }

    return (
        <div className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
            <h2 id="language-label" className="text-sm font-medium">
                {t(place.isSpace ? 'Language of the space' : 'Language of the admin')}
            </h2>
            <LanguageControl
                value={shown}
                onChange={choose}
                labelledBy="language-label"
                className="sm:w-56 sm:shrink-0"
            />
        </div>
    );
}
