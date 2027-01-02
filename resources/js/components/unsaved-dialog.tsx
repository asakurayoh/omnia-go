import { createContext, type ReactElement, type ReactNode, useContext, useEffect, useState } from 'react';

import { ConfirmDialog } from '@/components/confirm-dialog';
import { Dialog, DialogTrigger } from '@/components/ui/dialog';
import { useTranslate } from '@/lib/translate';

const ReportChanges = createContext<(changed: boolean) => void>(() => {});

/** Tells the `UnsavedDialog` around the component whether closing it now would lose changes. */
export function useUnsavedChanges(changed: boolean) {
    const report = useContext(ReportChanges);

    useEffect(() => {
        report(changed);

        // The content of a closed dialog is gone, and its changes with it.
        return () => report(false);
    }, [report, changed]);
}

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    /** The button that opens the dialog, and its content. Without them, only `open` opens it. */
    trigger?: ReactElement;
    triggerChildren?: ReactNode;
    /** The `DialogContent`. */
    children: ReactNode;
}

/**
 * A dialog that asks before it closes with changes: on Escape, a click outside and every close button. To close it
 * without asking, once the changes are saved, set `open` to false.
 */
export function UnsavedDialog({ open, onOpenChange, trigger, triggerChildren, children }: Props) {
    const t = useTranslate();
    const [changed, setChanged] = useState(false);
    const [asking, setAsking] = useState(false);

    return (
        <Dialog
            open={open}
            onOpenChange={(next, details) => {
                // Escape that already cancelled something else, such as a drag, closes nothing.
                if (!next && details.reason === 'escape-key' && details.event.defaultPrevented) {
                    details.cancel();
                } else if (!next && changed) {
                    details.cancel();
                    setAsking(true);
                } else {
                    onOpenChange(next);
                }
            }}
        >
            {trigger && <DialogTrigger render={trigger}>{triggerChildren}</DialogTrigger>}
            <ReportChanges.Provider value={setChanged}>{children}</ReportChanges.Provider>
            {/* Inside the other dialog, so that Escape and a click outside close this one only. */}
            <ConfirmDialog
                open={asking}
                onOpenChange={setAsking}
                title={t('Close without saving?')}
                description={t('Your changes will be lost.')}
                confirm={t('Close without saving')}
                onConfirm={() => {
                    setAsking(false);
                    onOpenChange(false);
                }}
            />
        </Dialog>
    );
}
