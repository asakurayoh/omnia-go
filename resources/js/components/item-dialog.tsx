import { useForm } from '@inertiajs/react';
import { type FormEvent, type RefObject, useEffect, useId, useRef } from 'react';

import { FieldError } from '@/components/field-error';
import { SubmitButton } from '@/components/submit-button';
import type { Field } from '@/components/type-editor/draft';
import { Button } from '@/components/ui/button';
import { DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { UnsavedDialog, useUnsavedChanges } from '@/components/unsaved-dialog';
import { scrollingDialog } from '@/lib/styles';
import { useTranslate } from '@/lib/translate';

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    /** The address that receives the item. */
    address: string;
    type: { name: string; definition: { fields: Field[] } };
    /** Called once the server has answered with the items and the type as they are now. */
    onAnswered: () => void;
}

/** Adds an item of a type, with an input for each of its fields. */
export function ItemDialog({ open, onOpenChange, type, ...props }: Props) {
    const t = useTranslate();
    const firstField = useRef<HTMLElement>(null);

    return (
        <UnsavedDialog open={open} onOpenChange={onOpenChange}>
            <DialogContent initialFocus={firstField} className={scrollingDialog}>
                <DialogHeader>
                    <DialogTitle className="pr-8 leading-snug">{t('Add: :name', { name: type.name })}</DialogTitle>
                </DialogHeader>
                {/* The dialog unmounts it when it closes, which forgets what was typed. */}
                <ItemForm
                    {...props}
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
    fields,
    firstField,
    onSaved,
    onAnswered,
}: Pick<Props, 'address' | 'onAnswered'> & {
    fields: Field[];
    firstField: RefObject<HTMLElement | null>;
    onSaved: () => void;
}) {
    const t = useTranslate();
    // The IDs of the fields come from people's data, which the IDs of the page can't hold.
    const prefix = useId();
    const element = useRef<HTMLFormElement>(null);
    const form = useForm<{ values: Record<string, string> }>({ values: {} });
    const { data, errors, processing } = form;
    useUnsavedChanges(fields.some((field) => data.values[field.id]));

    // After the render that shows the errors, and the fields that the type has by then.
    useEffect(() => {
        element.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
    }, [errors]);

    function save(event: FormEvent) {
        event.preventDefault();
        // The type may have changed since something was typed: only its fields of now are sent.
        form.transform(({ values }) => ({
            values: Object.fromEntries(fields.map((field) => [field.id, values[field.id] ?? ''])),
        }));
        form.post(address, {
            preserveScroll: true,
            onSuccess: () => {
                onSaved();
                onAnswered();
            },
            onError: onAnswered,
        });
    }

    return (
        <form ref={element} onSubmit={save} noValidate className="flex flex-col gap-4">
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
            <DialogFooter>
                <DialogClose render={<Button variant="outline" />}>{t('Cancel')}</DialogClose>
                <SubmitButton processing={processing}>{t('Add')}</SubmitButton>
            </DialogFooter>
        </form>
    );
}
