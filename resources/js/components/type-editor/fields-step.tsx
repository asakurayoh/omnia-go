import { ImageIcon, PencilIcon, PlusIcon, Trash2Icon } from 'lucide-react';
import { useRef, useState } from 'react';

import { FieldError } from '@/components/field-error';
import { SortableList } from '@/components/sortable-list';
import {
    deleteField,
    type Draft,
    type Field,
    type FieldKind,
    fieldKinds,
    maxFields,
    saveField,
} from '@/components/type-editor/draft';
import { NestedDialog } from '@/components/type-editor/nested-dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Switch } from '@/components/ui/switch';
import { cardList } from '@/lib/styles';
import { useTranslate } from '@/lib/translate';

interface Props {
    draft: Draft;
    change: (change: (draft: Draft) => Draft) => void;
}

const newField: Field = { id: '', name: '', kind: 'text', required: false };

export function FieldsStep({ draft, change }: Props) {
    const t = useTranslate();
    const [editing, setEditing] = useState<Field>();
    const [labelling, setLabelling] = useState(false);

    return (
        <>
            <div className="flex items-center gap-2 rounded-xl bg-card p-3 ring-1 ring-foreground/10">
                <ImageIcon className="size-4 shrink-0 text-muted-foreground" />
                <span className="min-w-0 flex-1 font-medium wrap-anywhere">{draft.imageLabel}</span>
                <span className="text-muted-foreground">{t('Image')}</span>
                <Button
                    variant="ghost"
                    size="icon"
                    aria-label={t('Edit :name', { name: draft.imageLabel })}
                    onClick={() => setLabelling(true)}
                >
                    <PencilIcon />
                </Button>
                {/* Keeps the kinds aligned: the image can't be deleted. */}
                <span className="size-8 shrink-0" />
            </div>
            {draft.fields.length > 0 && (
                <SortableList
                    items={draft.fields}
                    label={(field) => field.name}
                    onReorder={(fields) => change((old) => ({ ...old, fields }))}
                    className={cardList}
                >
                    {(field) => (
                        <>
                            <span className="min-w-0 flex-1 font-medium wrap-anywhere">{field.name}</span>
                            {field.required && (
                                <span className="rounded-sm bg-muted px-1.5 py-0.5 text-xs text-muted-foreground">
                                    {t('Required')}
                                </span>
                            )}
                            <span className="text-right text-muted-foreground">
                                {t(fieldKinds.find((kind) => kind.value === field.kind)!.label)}
                            </span>
                            <Button
                                variant="ghost"
                                size="icon"
                                aria-label={t('Edit :name', { name: field.name })}
                                onClick={() => setEditing(field)}
                            >
                                <PencilIcon />
                            </Button>
                            <Button
                                variant="ghost"
                                size="icon"
                                aria-label={t('Delete :name', { name: field.name })}
                                onClick={() => change((old) => deleteField(old, field.id))}
                            >
                                <Trash2Icon />
                            </Button>
                        </>
                    )}
                </SortableList>
            )}
            <Button
                variant="outline"
                className="self-start"
                disabled={draft.fields.length >= maxFields}
                onClick={() => setEditing(newField)}
            >
                <PlusIcon data-icon="inline-start" />
                {t('Add a field')}
            </Button>
            {editing && (
                <FieldDialog
                    field={editing}
                    others={draft.fields.filter((field) => field.id !== editing.id)}
                    onSave={(field) => {
                        change((old) => saveField(old, field));
                        setEditing(undefined);
                    }}
                    onClose={() => setEditing(undefined)}
                />
            )}
            {labelling && (
                <ImageDialog
                    label={draft.imageLabel}
                    onSave={(imageLabel) => {
                        change((old) => ({ ...old, imageLabel }));
                        setLabelling(false);
                    }}
                    onClose={() => setLabelling(false)}
                />
            )}
        </>
    );
}

function FieldDialog({
    field,
    others,
    onSave,
    onClose,
}: {
    field: Field;
    others: Field[];
    onSave: (field: Field) => void;
    onClose: () => void;
}) {
    const t = useTranslate();
    const [data, setData] = useState(field);
    const [error, setError] = useState<string>();
    const name = useRef<HTMLInputElement>(null);
    const kinds = fieldKinds.map((kind) => ({ value: kind.value, label: t(kind.label) }));

    function save() {
        const trimmed = data.name.trim();
        const taken = others.some((other) => other.name.toLocaleLowerCase() === trimmed.toLocaleLowerCase());
        if (!trimmed || taken) {
            setError(t(trimmed ? 'This field already exists.' : 'Enter a name for the field.'));
            name.current?.focus();
        } else {
            onSave({ ...data, name: trimmed });
        }
    }

    return (
        <NestedDialog
            title={t(field.id ? 'Edit the field' : 'Add a field')}
            confirm={t(field.id ? 'Save' : 'Add')}
            initialFocus={name}
            onConfirm={save}
            onClose={onClose}
        >
            <div className="flex flex-col gap-2">
                <Label htmlFor="field-name">{t('Field name')}</Label>
                <Input
                    ref={name}
                    id="field-name"
                    autoComplete="off"
                    maxLength={255}
                    value={data.name}
                    onChange={(event) => {
                        setData({ ...data, name: event.target.value });
                        setError(undefined);
                    }}
                    aria-invalid={error !== undefined}
                    aria-describedby={error && 'field-name-error'}
                />
                <FieldError id="field-name-error" message={error} />
            </div>
            <div className="flex flex-col gap-2">
                <Label id="field-kind-label">{t('Kind')}</Label>
                <Select
                    items={kinds}
                    value={data.kind}
                    onValueChange={(kind) => setData({ ...data, kind: kind as FieldKind })}
                >
                    <SelectTrigger aria-labelledby="field-kind-label" className="w-full">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectContent alignItemWithTrigger={false}>
                        {kinds.map((kind) => (
                            <SelectItem key={kind.value} value={kind.value}>
                                {kind.label}
                            </SelectItem>
                        ))}
                    </SelectContent>
                </Select>
            </div>
            {data.kind !== 'boolean' && (
                <Label>
                    <Switch checked={data.required} onCheckedChange={(required) => setData({ ...data, required })} />
                    {t('Required')}
                </Label>
            )}
        </NestedDialog>
    );
}

function ImageDialog({
    label,
    onSave,
    onClose,
}: {
    label: string;
    onSave: (label: string) => void;
    onClose: () => void;
}) {
    const t = useTranslate();
    const [value, setValue] = useState(label);
    const [failed, setFailed] = useState(false);
    const input = useRef<HTMLInputElement>(null);

    return (
        <NestedDialog
            title={t('Configure the image')}
            confirm={t('Save')}
            initialFocus={input}
            onConfirm={() => {
                if (value.trim()) {
                    onSave(value.trim());
                } else {
                    setFailed(true);
                    input.current?.focus();
                }
            }}
            onClose={onClose}
        >
            <div className="flex flex-col gap-2">
                <Label htmlFor="image-label">{t('Label')}</Label>
                <Input
                    ref={input}
                    id="image-label"
                    autoComplete="off"
                    maxLength={255}
                    value={value}
                    onChange={(event) => {
                        setValue(event.target.value);
                        setFailed(false);
                    }}
                    aria-invalid={failed}
                    aria-describedby={failed ? 'image-label-error' : undefined}
                />
                <FieldError id="image-label-error" message={failed ? t('Enter a label for the image.') : undefined} />
            </div>
        </NestedDialog>
    );
}
