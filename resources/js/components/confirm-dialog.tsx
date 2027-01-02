import type { ReactElement, ReactNode } from 'react';

import { SubmitButton } from '@/components/submit-button';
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
import { scrollingDialog } from '@/lib/styles';
import { useTranslate } from '@/lib/translate';

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    /** The button that opens the dialog, and its content. Without them, only `open` opens it. */
    trigger?: ReactElement;
    children?: ReactNode;
    title: string;
    /** Each of its lines is shown on a line of its own. */
    description: string;
    /** The text of the button that confirms. Without it, the dialog only says why nothing can be done. */
    confirm?: string;
    processing?: boolean;
    onConfirm?: () => void;
}

/** Asks before something is lost. */
export function ConfirmDialog({ trigger, children, title, description, confirm, processing, ...props }: Props) {
    const t = useTranslate();

    return (
        <Dialog open={props.open} onOpenChange={props.onOpenChange}>
            {trigger && <DialogTrigger render={trigger}>{children}</DialogTrigger>}
            <DialogContent role="alertdialog" className={scrollingDialog}>
                <DialogHeader>
                    <DialogTitle className="pr-8 leading-snug">{title}</DialogTitle>
                    <DialogDescription className="whitespace-pre-line">{description}</DialogDescription>
                </DialogHeader>
                <DialogFooter>
                    <DialogClose render={<Button variant="outline" />}>{t(confirm ? 'Cancel' : 'Close')}</DialogClose>
                    {confirm && (
                        <SubmitButton
                            type="button"
                            variant="destructive"
                            processing={processing ?? false}
                            onClick={props.onConfirm}
                        >
                            {confirm}
                        </SubmitButton>
                    )}
                </DialogFooter>
            </DialogContent>
        </Dialog>
    );
}
