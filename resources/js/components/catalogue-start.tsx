import { PlusIcon } from 'lucide-react';
import { useState } from 'react';

import type { ListedCollection } from '@/components/type-editor/draft';
import { TypeEditorDialog } from '@/components/type-editor/type-editor-dialog';
import { Button } from '@/components/ui/button';
import { type Text, useTranslate } from '@/lib/translate';
import type { Place } from '@/types/place';

const steps: { title: Text; text: Text }[] = [
    {
        title: 'Create an item type',
        text: 'It describes what you want to catalogue, such as books, and what you want to note about each one.',
    },
    {
        title: 'Put it in a collection',
        text: 'A collection groups items that belong together. Omnia suggests “My collection”.',
    },
    { title: 'Add your items', text: 'Each type has its page in the menu, under the name of its collection.' },
];

/** The welcome of a space without a type, which opens the editor of its first one. */
export function CatalogueStart({ place, collections }: { place: Place; collections: ListedCollection[] }) {
    const t = useTranslate();
    const [open, setOpen] = useState(false);

    return (
        <div className="mx-auto flex w-full max-w-lg flex-col items-start gap-5 md:pt-8">
            <div className="flex flex-col gap-1">
                <h1 className="text-2xl font-semibold">{t('Welcome to your catalogue')}</h1>
                <p className="text-muted-foreground">{t('Three steps are enough to start it.')}</p>
            </div>
            <ol className="flex flex-col gap-4">
                {steps.map(({ title, text }, index) => (
                    <li key={title} className="flex gap-3">
                        <span
                            aria-hidden
                            className="flex size-6.5 shrink-0 items-center justify-center rounded-full bg-muted font-semibold"
                        >
                            {index + 1}
                        </span>
                        <div className="flex flex-col">
                            <span className="font-semibold">{t(title)}</span>
                            <p className="text-muted-foreground">{t(text)}</p>
                        </div>
                    </li>
                ))}
            </ol>
            <Button size="xl" className="max-md:w-full" onClick={() => setOpen(true)}>
                <PlusIcon data-icon="inline-start" />
                {t('Create my first type')}
            </Button>
            <p className="text-sm text-muted-foreground">{t('Nothing is final: you can change everything later.')}</p>
            <TypeEditorDialog
                open={open}
                onOpenChange={setOpen}
                address={`${place.path}/item-types`}
                types={[]}
                collections={collections}
                initialStep={0}
            />
        </div>
    );
}
