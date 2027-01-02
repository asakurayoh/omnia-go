import { ImageIcon, LockIcon } from 'lucide-react';
import { useState } from 'react';

import {
    type Draft,
    fieldName,
    type HeadingField,
    type PageAreas,
    type PageField,
    pageField,
    replaceEntry,
} from '@/components/type-editor/draft';
import { NestedDialog } from '@/components/type-editor/nested-dialog';
import { PillBoard, PillZone } from '@/components/type-editor/pill-board';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { useTranslate } from '@/lib/translate';
import { cn } from '@/lib/utils';

interface Props {
    draft: Draft;
    change: (change: (draft: Draft) => Draft) => void;
}

const areas = { wide: 'wide column', narrow: 'narrow column', full: 'full width zone' } as const;

interface Configured {
    area: keyof PageAreas;
    entry: PageField;
}

export function PageStep({ draft, change }: Props) {
    const t = useTranslate();
    const [configured, setConfigured] = useState<Configured>();
    const first = draft.headings[0];
    const shown = [
        ...Object.values(draft.page).flat(),
        ...draft.headings.flatMap((heading) => [...heading.title, ...heading.subtitle]),
    ].map((entry) => entry.field_id);
    const missing = draft.fields.filter((field) => !shown.includes(field.id));
    const area = 'flex min-w-0 flex-col gap-2 rounded-lg border bg-background p-2.5';
    const label = (text: string) => <span className="font-medium text-muted-foreground">{text}</span>;
    const locked = (entries: HeadingField[]) => (
        <div className="flex flex-wrap gap-1.5">
            {entries.map((entry) => (
                <span
                    key={entry.field_id}
                    className={cn(
                        'rounded-full border border-muted-foreground px-3 py-1 font-medium wrap-anywhere',
                        entry.muted && 'font-normal text-muted-foreground',
                    )}
                >
                    {fieldName(draft.fields, entry.field_id)}
                </span>
            ))}
        </div>
    );

    return (
        <>
            <div className="grid gap-2.5 md:grid-cols-[7.5rem_minmax(0,1fr)]">
                <div className="flex h-14 items-center justify-center gap-1.5 rounded-lg bg-muted p-2 text-center text-muted-foreground wrap-anywhere md:h-40 md:flex-col">
                    <ImageIcon className="size-4 shrink-0" />
                    <span>{draft.imageLabel}</span>
                </div>
                <div className="flex min-w-0 flex-col gap-2.5">
                    <div className="flex flex-col gap-2 rounded-lg bg-muted p-2.5">
                        <span className="flex items-center gap-1.5 font-medium text-muted-foreground">
                            <LockIcon className="size-3.5" />
                            {t(draft.headings.length > 1 ? 'Header (model 1)' : 'Header')}
                        </span>
                        {first && locked(first.title)}
                        {first?.subtitle.length > 0 && locked(first.subtitle)}
                    </div>
                    <PillBoard
                        zones={areas}
                        lists={draft.page}
                        vertical
                        fields={draft.fields}
                        create={pageField}
                        onChange={(page) => change((old) => ({ ...old, page }))}
                        onConfigure={(zone, entry) => setConfigured({ area: zone, entry })}
                    >
                        <div className="grid gap-2.5 md:grid-cols-[3fr_2fr]">
                            <PillZone id="wide" className={area} label={label(t('Wide column'))} />
                            <PillZone id="narrow" className={area} label={label(t('Narrow column'))} />
                        </div>
                        <PillZone id="full" className={area} label={label(t('Full width'))} />
                    </PillBoard>
                </div>
            </div>
            <p className="text-muted-foreground">
                {missing.length > 0 &&
                    `${t('Not on the page yet: :fields.', { fields: missing.map((field) => field.name).join(', ') })} `}
                {t("An empty field isn't shown.")}
            </p>
            {configured && (
                <PageFieldDialog
                    name={fieldName(draft.fields, configured.entry.field_id)}
                    entry={configured.entry}
                    onSave={(saved) => {
                        change((old) => ({
                            ...old,
                            page: {
                                ...old.page,
                                [configured.area]: replaceEntry(old.page[configured.area], saved),
                            },
                        }));
                        setConfigured(undefined);
                    }}
                    onClose={() => setConfigured(undefined)}
                />
            )}
        </>
    );
}

function PageFieldDialog({
    name,
    entry,
    onSave,
    onClose,
}: {
    name: string;
    entry: PageField;
    onSave: (entry: PageField) => void;
    onClose: () => void;
}) {
    const t = useTranslate();
    const [data, setData] = useState(entry);

    return (
        <NestedDialog
            title={t('“:name” on the page', { name })}
            confirm={t('Save')}
            onConfirm={() => onSave(data)}
            onClose={onClose}
        >
            <Label>
                <Switch checked={data.show_label} onCheckedChange={(show_label) => setData({ ...data, show_label })} />
                {t('Show the label')}
            </Label>
        </NestedDialog>
    );
}
