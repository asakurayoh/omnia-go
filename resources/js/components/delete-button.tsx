import { router } from '@inertiajs/react';
import { Trash2Icon } from 'lucide-react';
import { useState } from 'react';

import { ConfirmDialog } from '@/components/confirm-dialog';
import { Button } from '@/components/ui/button';
import { toast } from '@/lib/toast';
import { translateMessage, useLanguage, useTranslate } from '@/lib/translate';

interface Props {
    /** The address of what to delete. */
    address: string;
    /** What the button of a row calls it. Without it, the button says "Delete" next to its icon. */
    name?: string;
    /** The question of the confirmation, and what the deletion does. */
    title: string;
    description: string;
    /** Whether it can't be deleted, for the reason that the title and the description give. */
    blocked?: boolean;
}

/** A button that deletes something, once confirmed. */
export function DeleteButton({ address, name, title, description, blocked }: Props) {
    const t = useTranslate();
    const language = useLanguage();
    const [open, setOpen] = useState(false);
    const [processing, setProcessing] = useState(false);

    return (
        <ConfirmDialog
            open={open}
            onOpenChange={setOpen}
            trigger={
                name === undefined ? (
                    <Button variant="destructive" />
                ) : (
                    <Button variant="ghost" size="icon" aria-label={t('Delete :name', { name })} />
                )
            }
            title={title}
            description={description}
            confirm={blocked ? undefined : t('Delete')}
            processing={processing}
            onConfirm={() =>
                router.delete(address, {
                    preserveScroll: true,
                    onStart: () => setProcessing(true),
                    onFinish: () => setProcessing(false),
                    // It was refused for something that changed since the page opened.
                    onError: (errors) => {
                        setOpen(false);
                        toast.error(translateMessage(language, Object.values(errors)[0]));
                    },
                })
            }
        >
            <Trash2Icon data-icon={name === undefined ? 'inline-start' : undefined} />
            {name === undefined && t('Delete')}
        </ConfirmDialog>
    );
}
