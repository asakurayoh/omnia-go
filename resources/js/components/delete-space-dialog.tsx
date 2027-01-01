import { Form } from '@inertiajs/react';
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
    /** The name of the space, for the admin only: the space itself never shows it. */
    name?: string;
    /** What to type to confirm. */
    shortName: string;
    /** Where to send the deletion. */
    action: string;
    /** The button that opens the dialog, and its content. */
    trigger: ReactElement;
    children: ReactNode;
}

/** Deletes a space once its short name is typed. */
export function DeleteSpaceDialog({ id, name, shortName, action, trigger, children }: Props) {
    const t = useTranslate();
    const field = useRef<HTMLInputElement>(null);

    return (
        <Dialog>
            <DialogTrigger render={trigger}>{children}</DialogTrigger>
            <DialogContent initialFocus={field} className={scrollingDialog}>
                <DialogHeader>
                    <DialogTitle className="pr-8 leading-snug">
                        {name ? t('Delete :name?', { name }) : t('Delete this space?')}
                    </DialogTitle>
                    <DialogDescription>{t(deletionWarning)}</DialogDescription>
                </DialogHeader>
                {/* The dialog unmounts it when it closes, which forgets what was typed. */}
                <Confirmation id={id} shortName={shortName} action={action} field={field} />
            </DialogContent>
        </Dialog>
    );
}

function Confirmation({
    id,
    shortName,
    action,
    field,
}: Pick<Props, 'id' | 'shortName' | 'action'> & { field: RefObject<HTMLInputElement | null> }) {
    const t = useTranslate();
    const [typed, setTyped] = useState('');
    // The server trims what it receives.
    const matches = typed.trim() === shortName;

    return (
        <Form action={action} method="delete" onError={() => field.current?.focus()} className="flex flex-col gap-4">
            {({ errors, processing }) => (
                <>
                    <input type="hidden" name="id" value={id} />
                    <div className="flex flex-col gap-2">
                        <p id="delete-help" className="text-sm font-medium">
                            <Translated text="Type :name to confirm" values={{ name: <CopyName name={shortName} /> }} />
                        </p>
                        <Input
                            ref={field}
                            name="short_name"
                            aria-label={t('Confirmation text')}
                            aria-invalid={errors.short_name !== undefined}
                            aria-describedby={errors.short_name ? 'delete-error delete-help' : 'delete-help'}
                            autoComplete="off"
                            autoCapitalize="none"
                            autoCorrect="off"
                            spellCheck={false}
                            value={typed}
                            onChange={(event) => setTyped(event.target.value)}
                        />
                        <FieldError id="delete-error" message={errors.short_name} />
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
