import { PlusIcon, Trash2Icon } from 'lucide-react';
import { useState } from 'react';

import { SortableList } from '@/components/sortable-list';
import {
    addHeading,
    alwaysSuits,
    type Draft,
    fieldName,
    type Heading,
    type HeadingField,
    headingField,
    type HeadingZones,
    maxAffix,
    maxHeadings,
    replaceEntry,
    setNeed,
    setZones,
} from '@/components/type-editor/draft';
import { NestedDialog } from '@/components/type-editor/nested-dialog';
import { PillBoard, PillZone } from '@/components/type-editor/pill-board';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { useTranslate } from '@/lib/translate';

interface Props {
    draft: Draft;
    change: (change: (draft: Draft) => Draft) => void;
}

const zones = { title: 'title zone', subtitle: 'subtitle zone' } as const;

interface Configured {
    key: string;
    zone: keyof HeadingZones;
    entry: HeadingField;
}

export function HeaderStep({ draft, change }: Props) {
    const t = useTranslate();
    const [configured, setConfigured] = useState<Configured>();
    const many = draft.headings.length > 1;
    // The number of the first model that suits every item, or 0.
    const always = draft.headings.findIndex((heading) => alwaysSuits(heading, draft.fields)) + 1;

    return (
        <>
            {many && (
                <p className="text-muted-foreground">{t('Order matters: Omnia takes the first model that suits.')}</p>
            )}
            <SortableList
                items={draft.headings.map((heading) => ({ id: heading.key, heading }))}
                label={({ id }) =>
                    t('model :number', { number: draft.headings.findIndex((heading) => heading.key === id) + 1 })
                }
                onReorder={(items) => change((old) => ({ ...old, headings: items.map((item) => item.heading) }))}
                className="flex flex-col gap-2.5"
                itemClassName="items-start gap-2 rounded-xl border bg-card p-2.5"
            >
                {({ heading }) => (
                    <Model
                        heading={heading}
                        number={draft.headings.indexOf(heading) + 1}
                        always={always}
                        draft={draft}
                        change={change}
                        onConfigure={(zone, entry) => setConfigured({ key: heading.key, zone, entry })}
                    />
                )}
            </SortableList>
            <div className="flex flex-wrap items-center gap-2">
                <Button
                    variant="outline"
                    disabled={draft.headings.length >= maxHeadings}
                    onClick={() => change(addHeading)}
                >
                    <PlusIcon data-icon="inline-start" />
                    {t('Add a model')}
                </Button>
                {!many && (
                    <span className="text-muted-foreground">
                        {t('For another header when some fields are filled in.')}
                    </span>
                )}
            </div>
            {always === 0 && (
                <p className="text-muted-foreground">
                    {t('If no model suits, Omnia will show “:name without a title”.', {
                        name: draft.name.trim() || t('Item'),
                    })}
                </p>
            )}
            {configured && (
                <HeadingFieldDialog
                    name={fieldName(draft.fields, configured.entry.field_id)}
                    entry={configured.entry}
                    onSave={(saved) => {
                        const { key, zone } = configured;
                        change((old) => {
                            const heading = old.headings.find((other) => other.key === key)!;
                            const { title, subtitle } = heading;
                            const replaced = replaceEntry(heading[zone], saved);

                            return setZones(old, key, { title, subtitle, [zone]: replaced });
                        });
                        setConfigured(undefined);
                    }}
                    onClose={() => setConfigured(undefined)}
                />
            )}
        </>
    );
}

function Model({
    heading,
    number,
    always,
    draft,
    change,
    onConfigure,
}: Props & {
    heading: Heading;
    number: number;
    always: number;
    onConfigure: (zone: keyof HeadingZones, entry: HeadingField) => void;
}) {
    const t = useTranslate();
    const many = draft.headings.length > 1;
    const fields = [...heading.title, ...heading.subtitle].map((entry) =>
        draft.fields.find((field) => field.id === entry.field_id)!,
    );
    const zoneClass = 'grid gap-x-2 rounded-lg p-0.5 sm:grid-cols-[7rem_minmax(0,1fr)]';
    const zoneLabel = 'leading-6 text-muted-foreground sm:leading-8';

    return (
        <>
            {many && <span className="min-w-3 font-semibold leading-7">{number}</span>}
            <section aria-label={t('Model :number', { number })} className="flex min-w-0 flex-1 flex-col gap-1.5">
                <PillBoard
                    zones={zones}
                    lists={{ title: heading.title, subtitle: heading.subtitle }}
                    fields={draft.fields}
                    create={headingField}
                    onChange={(lists) => change((old) => setZones(old, heading.key, lists))}
                    onConfigure={onConfigure}
                >
                    <PillZone
                        id="title"
                        className={zoneClass}
                        label={<span className={zoneLabel}>{t('Title zone')}</span>}
                    />
                    <PillZone
                        id="subtitle"
                        className={zoneClass}
                        label={<span className={zoneLabel}>{t('Subtitle zone')}</span>}
                    />
                </PillBoard>
                {(many || heading.needs.length > 0) && (
                    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 border-t pt-2">
                        <span>{t('Use this model if these fields are filled in:')}</span>
                        {fields.map((field) => (
                            <Label key={field.id} className="font-normal wrap-anywhere">
                                <Checkbox
                                    checked={heading.needs.includes(field.id)}
                                    onCheckedChange={(needed) =>
                                        change((old) => setNeed(old, heading.key, field.id, needed))
                                    }
                                />
                                {field.name}
                            </Label>
                        ))}
                        {always > 0 && number > always ? (
                            <span className="text-destructive">
                                {t('Never used: model :number comes first and always suits.', { number: always })}
                            </span>
                        ) : (
                            heading.needs.length === 0 && (
                                <span className="text-muted-foreground">
                                    {t(
                                        alwaysSuits(heading, draft.fields)
                                            ? 'No field checked: it always suits.'
                                            : 'No field checked: it suits unless its title is empty.',
                                    )}
                                </span>
                            )
                        )}
                    </div>
                )}
            </section>
            {many && (
                <Button
                    variant="ghost"
                    size="icon"
                    aria-label={t('Delete model :number', { number })}
                    onClick={() =>
                        change((old) => ({
                            ...old,
                            headings: old.headings.filter((other) => other.key !== heading.key),
                        }))
                    }
                >
                    <Trash2Icon />
                </Button>
            )}
        </>
    );
}

const appearances = [
    { muted: false, label: 'Normal', hint: 'Like the rest of the zone' },
    { muted: true, label: 'Muted', hint: 'Paler and less bold' },
] as const;

function HeadingFieldDialog({
    name,
    entry,
    onSave,
    onClose,
}: {
    name: string;
    entry: HeadingField;
    onSave: (entry: HeadingField) => void;
    onClose: () => void;
}) {
    const t = useTranslate();
    const [data, setData] = useState(entry);

    return (
        <NestedDialog
            title={t('“:name” in this model', { name })}
            confirm={t('Save')}
            onConfirm={() => onSave(data)}
            onClose={onClose}
        >
            <div className="grid grid-cols-2 gap-3">
                {(['before', 'after'] as const).map((side) => (
                    <div key={side} className="flex flex-col gap-2">
                        <Label htmlFor={`text-${side}`}>{t(side === 'before' ? 'Text before' : 'Text after')}</Label>
                        <Input
                            id={`text-${side}`}
                            autoComplete="off"
                            maxLength={maxAffix}
                            value={data[side]}
                            onChange={(event) => setData({ ...data, [side]: event.target.value })}
                        />
                    </div>
                ))}
            </div>
            <fieldset className="flex flex-col gap-2">
                <legend className="mb-2 font-medium">{t('Appearance')}</legend>
                <RadioGroup
                    value={data.muted}
                    onValueChange={(muted) => setData({ ...data, muted: muted as boolean })}
                    className="grid-cols-2"
                >
                    {appearances.map(({ muted, label, hint }) => (
                        <Label
                            key={label}
                            className="items-start rounded-lg border p-2.5 has-data-checked:border-primary"
                        >
                            <RadioGroupItem value={muted} />
                            <span className="flex flex-col gap-1">
                                <span className={muted ? 'font-normal text-muted-foreground' : undefined}>
                                    {t(label)}
                                </span>
                                <span className="font-normal leading-normal text-muted-foreground">{t(hint)}</span>
                            </span>
                        </Label>
                    ))}
                </RadioGroup>
            </fieldset>
        </NestedDialog>
    );
}
