import { useForm } from '@inertiajs/react';
import { type FormEvent, type ReactElement, type ReactNode, type RefObject, useRef, useState } from 'react';

import { FieldError } from '@/components/field-error';
import { SubmitButton } from '@/components/submit-button';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { UnsavedDialog, useUnsavedChanges } from '@/components/unsaved-dialog';
import { scrollingDialog } from '@/lib/styles';
import { useTranslate } from '@/lib/translate';
import { typeIcon } from '@/lib/type-icons';

export interface ItemType {
    id: number;
    plural: string;
    icon: string;
}

export interface Collection {
    id: number;
    name: string;
    typeIds: number[];
}

interface Props {
    /** The address of the list of collections. */
    address: string;
    /** The types of the space, in order. */
    types: ItemType[];
    /** The collection to edit. Without it, the dialog creates one. */
    collection?: Collection;
    /** Whether it would be the first collection of the space, which starts filled in. */
    first?: boolean;
    /** The button that opens the dialog, and its content. */
    trigger: ReactElement;
    children: ReactNode;
}

/** Creates or edits a collection. */
export function CollectionDialog({ trigger, children, ...props }: Props) {
    const t = useTranslate();
    const [open, setOpen] = useState(false);
    const name = useRef<HTMLInputElement>(null);

    return (
        <UnsavedDialog open={open} onOpenChange={setOpen} trigger={trigger} triggerChildren={children}>
            <DialogContent initialFocus={name} className={scrollingDialog}>
                <DialogHeader>
                    <DialogTitle className="pr-8 leading-snug">
                        {t(props.collection ? 'Edit the collection' : 'New collection')}
                    </DialogTitle>
                </DialogHeader>
                {/* The dialog unmounts it when it closes, which forgets what was typed. */}
                <CollectionForm {...props} nameField={name} onSaved={() => setOpen(false)} />
            </DialogContent>
        </UnsavedDialog>
    );
}

function CollectionForm({
    address,
    types,
    collection,
    first,
    nameField,
    onSaved,
}: Omit<Props, 'trigger' | 'children'> & { nameField: RefObject<HTMLInputElement | null>; onSaved: () => void }) {
    const t = useTranslate();
    const typeList = useRef<HTMLFieldSetElement>(null);
    // In the order of the types, so that checking a box again changes nothing.
    const inOrder = (ids: number[]) => types.filter((type) => ids.includes(type.id)).map((type) => type.id);
    const form = useForm({
        name: collection?.name ?? (first ? t('My collection') : ''),
        types: inOrder(collection?.typeIds ?? (first ? types.map((type) => type.id) : [])),
    });
    const { data, errors, processing } = form;
    useUnsavedChanges(form.isDirty);

    function save(event: FormEvent) {
        event.preventDefault();
        form.submit(collection ? 'put' : 'post', collection ? `${address}/${collection.id}` : address, {
            preserveScroll: true,
            onSuccess: onSaved,
            onError: (refused) =>
                refused.name
                    ? nameField.current?.focus()
                    : typeList.current?.querySelector<HTMLElement>('[role=checkbox]')?.focus(),
        });
    }

    return (
        <form onSubmit={save} noValidate className="flex flex-col gap-4">
            <div className="flex flex-col gap-2">
                <Label htmlFor="collection-name">{t('Name')}</Label>
                <Input
                    ref={nameField}
                    id="collection-name"
                    autoComplete="off"
                    value={data.name}
                    onChange={(event) => form.setData('name', event.target.value)}
                    aria-invalid={errors.name !== undefined}
                    aria-describedby={errors.name && 'collection-name-error'}
                />
                <FieldError id="collection-name-error" message={errors.name} />
            </div>
            <fieldset
                ref={typeList}
                aria-describedby={errors.types && 'collection-types-error'}
                className="flex min-w-0 flex-col gap-2"
            >
                <legend className="mb-2 font-medium">{t('What does it contain?')}</legend>
                <div className="flex max-h-48 flex-col overflow-y-auto rounded-lg border p-1">
                    {types.map((type) => {
                        const Icon = typeIcon(type.icon);

                        return (
                            <Label key={type.id} className="rounded-md px-2 py-2 hover:bg-muted">
                                <Checkbox
                                    checked={data.types.includes(type.id)}
                                    onCheckedChange={(checked) =>
                                        form.setData(
                                            'types',
                                            inOrder(
                                                checked
                                                    ? [...data.types, type.id]
                                                    : data.types.filter((id) => id !== type.id),
                                            ),
                                        )
                                    }
                                    aria-invalid={errors.types !== undefined}
                                />
                                <Icon className="size-4 shrink-0 text-muted-foreground" />
                                <span className="min-w-0 leading-normal">{type.plural}</span>
                            </Label>
                        );
                    })}
                </div>
                <FieldError id="collection-types-error" message={errors.types} />
            </fieldset>
            <DialogFooter>
                <DialogClose render={<Button variant="outline" />}>{t('Cancel')}</DialogClose>
                <SubmitButton processing={processing}>{t(collection ? 'Save' : 'Create the collection')}</SubmitButton>
            </DialogFooter>
        </form>
    );
}
