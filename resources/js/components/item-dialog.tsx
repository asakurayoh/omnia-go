import { useForm } from '@inertiajs/react';
import { type ChangeEvent, type FormEvent, type RefObject, useEffect, useId, useRef, useState } from 'react';

import { FieldError } from '@/components/field-error';
import { ItemThumbnail } from '@/components/item-thumbnail';
import { SubmitButton } from '@/components/submit-button';
import type { Field } from '@/components/type-editor/draft';
import { Button } from '@/components/ui/button';
import { DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { UnsavedDialog, useUnsavedChanges } from '@/components/unsaved-dialog';
import { writtenValue } from '@/lib/item-values';
import { scrollingDialog } from '@/lib/styles';
import { useLanguage, useTranslate } from '@/lib/translate';

// The server refuses a larger image, and a much larger request before it can say why.
const maxImageBytes = 10 * 1024 * 1024;

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    /** The address that receives the item: the list of its type to add it, its own to change it. */
    address: string;
    /** The item to edit. Without it, the dialog adds one. */
    item?: { version: number; values: Record<string, string>; thumbnail: string };
    type: { name: string; icon: string; definition: { image_label: string; fields: Field[] } };
    /** Called once the server has answered with the items and the type as they are now. */
    onAnswered?: () => void;
}

/** Adds or edits an item of a type, with an input for each of its fields. */
export function ItemDialog({ open, onOpenChange, type, ...props }: Props) {
    const t = useTranslate();
    const firstField = useRef<HTMLElement>(null);

    return (
        <UnsavedDialog open={open} onOpenChange={onOpenChange}>
            <DialogContent initialFocus={firstField} className={scrollingDialog}>
                <DialogHeader>
                    <DialogTitle className="pr-8 leading-snug">
                        {t(props.item ? 'Edit: :name' : 'Add: :name', { name: type.name })}
                    </DialogTitle>
                </DialogHeader>
                {/* The dialog unmounts it when it closes, which forgets what was typed. */}
                <ItemForm
                    {...props}
                    icon={type.icon}
                    imageLabel={type.definition.image_label}
                    fields={type.definition.fields}
                    firstField={firstField}
                    onSaved={() => onOpenChange(false)}
                />
            </DialogContent>
        </UnsavedDialog>
    );
}

function ItemForm({
    address,
    item,
    icon,
    imageLabel,
    fields,
    firstField,
    onSaved,
    onAnswered,
}: Pick<Props, 'address' | 'item' | 'onAnswered'> & {
    icon: string;
    imageLabel: string;
    fields: Field[];
    firstField: RefObject<HTMLElement | null>;
    onSaved: () => void;
}) {
    const t = useTranslate();
    const language = useLanguage();
    // The IDs of the fields come from people's data, which the IDs of the page can't hold.
    const prefix = useId();
    const element = useRef<HTMLFormElement>(null);
    // The item as it was when the dialog opened. After a refusal, the page receives the one saved elsewhere meanwhile:
    // sending its version would let a second try overwrite it.
    const [initial] = useState(() => ({
        version: item?.version,
        thumbnail: item?.thumbnail ?? '',
        values: Object.fromEntries(
            fields.map((field) => [field.id, writtenValue(field.kind, item?.values[field.id] ?? '', language)]),
        ),
    }));
    const form = useForm<{
        values: Record<string, string>;
        version?: number;
        image: File | null;
        remove_image: boolean;
    }>({ values: initial.values, version: initial.version, image: null, remove_image: false });
    const { data, errors, processing } = form;
    useUnsavedChanges(
        data.image !== null ||
            data.remove_image ||
            fields.some((field) => (data.values[field.id] ?? '') !== (initial.values[field.id] ?? '')),
    );

    const [refusals, setRefusals] = useState(0);
    // After the render that shows the errors, and the fields that the type has by then.
    useEffect(() => {
        element.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
    }, [refusals]);

    /** Keeps the chosen file, unless it's too large: tells whether it did. */
    function chooseImage(file: File) {
        if (file.size > maxImageBytes) {
            form.setError('image', t('Choose an image of 10 MB or less.'));

            return false;
        }
        form.clearErrors('image');
        form.setData((data) => ({ ...data, image: file, remove_image: false }));

        return true;
    }

    function removeImage() {
        form.clearErrors('image');
        form.setData((data) => ({ ...data, image: null, remove_image: initial.thumbnail !== '' }));
    }

    function save(event: FormEvent) {
        event.preventDefault();
        // The type may have changed since something was typed: only its fields of now are sent. The rest is left out when
        // it has no value: with a file, the request is a form, where null and undefined arrive as texts.
        form.transform(({ values, version, image, remove_image }) => ({
            values: Object.fromEntries(fields.map((field) => [field.id, values[field.id] ?? ''])),
            ...(version !== undefined && { version }),
            ...(image && { image }),
            ...(remove_image && { remove_image }),
        }));
        form.submit(item ? 'put' : 'post', address, {
            preserveScroll: true,
            onSuccess: () => {
                onSaved();
                onAnswered?.();
            },
            onError: () => {
                setRefusals((count) => count + 1);
                onAnswered?.();
            },
        });
    }

    return (
        <form ref={element} onSubmit={save} noValidate className="flex flex-col gap-4">
            <ImageField
                icon={icon}
                label={imageLabel}
                saved={data.remove_image ? '' : initial.thumbnail}
                file={data.image}
                error={errors.image}
                onChoose={chooseImage}
                onRemove={removeImage}
            />
            {fields.map((field, index) => {
                const id = `${prefix}-${index}`;
                const error = errors[`values.${field.id}`];
                const value = data.values[field.id] ?? '';
                const change = (next: string) => form.setData('values', { ...data.values, [field.id]: next });
                const control = {
                    id,
                    ref: index === 0 ? (node: HTMLElement | null) => void (firstField.current = node) : undefined,
                    'aria-invalid': error !== undefined,
                    'aria-describedby': error && `${id}-error`,
                };
                const typed = { ...control, value, autoComplete: 'off' };

                return (
                    <div key={field.id} className="flex flex-col gap-2">
                        {field.kind === 'boolean' ? (
                            <Label className="leading-normal wrap-anywhere">
                                <Switch
                                    {...control}
                                    checked={value === 'true'}
                                    onCheckedChange={(checked) => change(checked ? 'true' : '')}
                                />
                                <span className="min-w-0">{field.name}</span>
                            </Label>
                        ) : (
                            <>
                                <Label htmlFor={id} className="block leading-normal wrap-anywhere">
                                    {field.name}
                                    {!field.required && (
                                        <span className="font-normal text-muted-foreground"> {t('(optional)')}</span>
                                    )}
                                </Label>
                                {field.kind === 'long_text' ? (
                                    <Textarea
                                        {...typed}
                                        rows={5}
                                        maxLength={20000}
                                        className="field-sizing-fixed"
                                        onChange={(event) => change(event.target.value)}
                                    />
                                ) : (
                                    <Input
                                        {...typed}
                                        // Not "number", which refuses the comma that French writes.
                                        inputMode={field.kind === 'number' ? 'decimal' : undefined}
                                        maxLength={field.kind === 'text' ? 255 : undefined}
                                        onChange={(event) => change(event.target.value)}
                                    />
                                )}
                            </>
                        )}
                        <FieldError id={`${id}-error`} message={error} />
                    </div>
                );
            })}
            <FieldError id={`${prefix}-error`} message={errors.values} />
            <FieldError id={`${prefix}-version-error`} message={errors.version} />
            <DialogFooter>
                <DialogClose render={<Button variant="outline" />}>{t('Cancel')}</DialogClose>
                <SubmitButton processing={processing}>{t(item ? 'Save' : 'Add')}</SubmitButton>
            </DialogFooter>
        </form>
    );
}

/** The main image of an item: its preview, and the buttons that choose and remove it. */
function ImageField({
    icon,
    label,
    saved,
    file,
    error,
    onChoose,
    onRemove,
}: {
    icon: string;
    label: string;
    /** The address of the image that the item keeps without another choice, or empty. */
    saved: string;
    file: File | null;
    error?: string;
    onChoose: (file: File) => boolean;
    onRemove: () => void;
}) {
    const t = useTranslate();
    const id = useId();
    const input = useRef<HTMLInputElement>(null);
    const choose = useRef<HTMLButtonElement>(null);
    // The address of the chosen file, which the browser keeps in memory until it's revoked.
    const [preview, setPreview] = useState('');

    useEffect(() => () => URL.revokeObjectURL(preview), [preview]);

    // Removing the image drops its preview. The file itself can't drive it: the form copies it with each change.
    if (!file && preview) {
        setPreview('');
    }
    const shown = preview || saved;

    function picked(event: ChangeEvent<HTMLInputElement>) {
        const chosen = event.target.files?.[0];
        // Otherwise, choosing the same file again would change nothing.
        event.target.value = '';
        if (chosen && onChoose(chosen)) {
            setPreview(URL.createObjectURL(chosen));
        }
    }

    return (
        <div role="group" aria-labelledby={`${id}-label`} className="flex flex-col gap-2">
            <span id={`${id}-label`} className="text-sm leading-normal font-medium wrap-anywhere">
                {label}
                <span className="font-normal text-muted-foreground"> {t('(optional)')}</span>
            </span>
            <div className="flex items-center gap-3">
                <ItemThumbnail icon={icon} src={shown} className="size-20" />
                <div className="flex min-w-0 flex-wrap gap-2">
                    <Button
                        ref={choose}
                        id={`${id}-choose`}
                        variant="outline"
                        aria-labelledby={`${id}-choose ${id}-label`}
                        aria-invalid={error !== undefined}
                        aria-describedby={error && `${id}-error`}
                        onClick={() => input.current?.click()}
                    >
                        {t(shown ? 'Change the image' : 'Choose an image')}
                    </Button>
                    {shown && (
                        <Button
                            id={`${id}-remove`}
                            variant="ghost"
                            aria-labelledby={`${id}-remove ${id}-label`}
                            onClick={() => {
                                onRemove();
                                // This button leaves with the image.
                                choose.current?.focus();
                            }}
                        >
                            {t('Remove the image')}
                        </Button>
                    )}
                </div>
            </div>
            <input
                ref={input}
                type="file"
                accept="image/jpeg,image/png,image/gif,image/bmp,image/webp"
                hidden
                onChange={picked}
            />
            <FieldError id={`${id}-error`} message={error} />
        </div>
    );
}
