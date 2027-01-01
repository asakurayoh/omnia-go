import { Form, router } from '@inertiajs/react';
import { type ReactElement, type ReactNode, type RefObject, useRef, useState } from 'react';

import { CopyName } from '@/components/copy-name';
import { FieldError } from '@/components/field-error';
import { SubmitButton } from '@/components/submit-button';
import { Translated } from '@/components/translated';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { scrollingDialog } from '@/lib/styles';
import { type Text, useTranslate } from '@/lib/translate';

export const deletionWarning = "The space and everything in it will be deleted. You can't undo this." satisfies Text;

interface Props {
    id: number;
    name: string;
    /** Where to send the deletion. */
    action: string;
    /** The button that opens the dialog, and its content. */
    trigger: ReactElement;
    children: ReactNode;
}

/** Deletes a space once its name is typed. */
export function DeleteSpaceDialog({ id, name, action, trigger, children }: Props) {
    const t = useTranslate();
    const field = useRef<HTMLInputElement>(null);

    return (
        <Dialog>
            <DialogTrigger render={trigger}>{children}</DialogTrigger>
            <DialogContent initialFocus={field} className={scrollingDialog}>
                <DialogHeader>
                    <DialogTitle className="pr-8 leading-snug">{t('Delete :name?', { name })}</DialogTitle>
                    <DialogDescription>{t(deletionWarning)}</DialogDescription>
                </DialogHeader>
                {/* The dialog unmounts it when it closes, which forgets what was typed. */}
                <Confirmation id={id} name={name} action={action} field={field} />
            </DialogContent>
        </Dialog>
    );
}

function Confirmation({
    id,
    name,
    action,
    field,
}: Pick<Props, 'id' | 'name' | 'action'> & { field: RefObject<HTMLInputElement | null> }) {
    const t = useTranslate();
    const [typed, setTyped] = useState('');
    // The server trims what it receives.
    const matches = typed.trim() === name.trim();

    return (
        <Form
            action={action}
            method="delete"
            onError={() => field.current?.focus()}
            // The server asks for it in the session of the space, which the admin doesn't read.
            onSuccess={() => router.clearHistory()}
            className="flex flex-col gap-4"
        >
            {({ errors, processing }) => (
                <>
                    <input type="hidden" name="id" value={id} />
                    <div className="flex flex-col gap-2">
                        <p id="delete-help" className="text-sm font-medium">
                            <Translated text="Type :name to confirm" values={{ name: <CopyName name={name} /> }} />
                        </p>
                        <Input
                            ref={field}
                            name="name"
                            aria-label={t('Name of the space')}
                            aria-invalid={errors.name !== undefined}
                            aria-describedby={errors.name ? 'delete-error delete-help' : 'delete-help'}
                            autoComplete="off"
                            autoCapitalize="none"
                            autoCorrect="off"
                            spellCheck={false}
                            value={typed}
                            onChange={(event) => setTyped(event.target.value)}
                        />
                        <FieldError id="delete-error" message={errors.name} />
                    </div>
                    <DialogFooter>
                        <DialogClose render={<Button variant="outline" />}>{t('Cancel')}</DialogClose>
                        {/* Disabled, it also keeps Enter from sending the form. */}
                        <SubmitButton variant="destructive" processing={processing} disabled={!matches || processing}>
                            {t('Delete')}
                        </SubmitButton>
                    </DialogFooter>
                </>
            )}
        </Form>
    );
}
