import type { FormEvent, KeyboardEvent, ReactNode, RefObject } from 'react';

import { Button } from '@/components/ui/button';
import { Dialog, DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { scrollingDialog } from '@/lib/styles';
import { useTranslate } from '@/lib/translate';

interface Props {
    title: string;
    /** The text of the button that confirms. */
    confirm: string;
    /** The input that starts with the focus. */
    initialFocus?: RefObject<HTMLElement | null>;
    onConfirm: () => void;
    onClose: () => void;
    children: ReactNode;
}

/** A dialog over the editor of a type, whose changes are kept only when confirmed, with its button or Enter. */
export function NestedDialog({ title, confirm, initialFocus, onConfirm, onClose, children }: Props) {
    const t = useTranslate();

    function submit(event: FormEvent) {
        event.preventDefault();
        onConfirm();
    }

    // Switches and radio buttons don't submit their form by themselves.
    function confirmOnEnter(event: KeyboardEvent) {
        const role = (event.target as HTMLElement).getAttribute('role');
        if (event.key === 'Enter' && (role === 'switch' || role === 'radio')) {
            event.preventDefault();
            event.stopPropagation();
            onConfirm();
        }
    }

    return (
        <Dialog open onOpenChange={(open) => !open && onClose()}>
            <DialogContent initialFocus={initialFocus} className={scrollingDialog}>
                <DialogHeader>
                    <DialogTitle className="pr-8 leading-snug">{title}</DialogTitle>
                </DialogHeader>
                <form onSubmit={submit} onKeyDownCapture={confirmOnEnter} noValidate className="flex flex-col gap-4">
                    {children}
                    <DialogFooter>
                        <DialogClose render={<Button variant="outline" />}>{t('Cancel')}</DialogClose>
                        <Button type="submit">{confirm}</Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
