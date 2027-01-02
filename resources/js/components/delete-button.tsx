import { router } from '@inertiajs/react';
import { Trash2Icon } from 'lucide-react';
import { useState } from 'react';

import { ConfirmDialog } from '@/components/confirm-dialog';
import { Button } from '@/components/ui/button';
import { useTranslate } from '@/lib/translate';

interface Props {
    /** The address of what to delete. */
    address: string;
    /** What the button calls it. */
    name: string;
    /** The question of the confirmation, and what the deletion does. */
    title: string;
    description: string;
}

/** The button of a row that deletes it, once confirmed. */
export function DeleteButton({ address, name, title, description }: Props) {
    const t = useTranslate();
    const [open, setOpen] = useState(false);
    const [processing, setProcessing] = useState(false);

    return (
        <ConfirmDialog
            open={open}
            onOpenChange={setOpen}
            trigger={<Button variant="ghost" size="icon" aria-label={t('Delete :name', { name })} />}
            title={title}
            description={description}
            confirm={t('Delete')}
            processing={processing}
            onConfirm={() =>
                router.delete(address, {
                    preserveScroll: true,
                    onStart: () => setProcessing(true),
                    onFinish: () => setProcessing(false),
                })
            }
        >
            <Trash2Icon />
        </ConfirmDialog>
    );
}
