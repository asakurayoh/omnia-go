import { Form } from '@inertiajs/react';
import { PencilIcon } from 'lucide-react';
import { useRef, useState } from 'react';

import { Details } from '@/components/details';
import { NameField } from '@/components/name-field';
import { SubmitButton } from '@/components/submit-button';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { PlaceLayout } from '@/layouts/place-layout';
import { scrollingDialog } from '@/lib/styles';
import { useTranslate } from '@/lib/translate';
import { roleLabels } from '@/types/place';
import type { Place, Role } from '@/types/place';

interface Props {
    place: Place;
    name: string;
    email: string;
    role: Role;
}

export default function Show({ place, name, email, role }: Props) {
    const t = useTranslate();

    return (
        <PlaceLayout place={place}>
            <h1 className="text-2xl font-semibold">{t('Profile')}</h1>
            <Details
                items={[
                    { label: t('Your name'), value: name, action: <EditNameDialog place={place} name={name} /> },
                    { label: t('Email'), value: email },
                    { label: t('Role'), value: t(roleLabels[role]) },
                ]}
            />
        </PlaceLayout>
    );
}

function EditNameDialog({ place, name }: { place: Place; name: string }) {
    const t = useTranslate();
    const field = useRef<HTMLInputElement>(null);
    const [open, setOpen] = useState(false);

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button variant="outline" />}>
                <PencilIcon data-icon="inline-start" />
                {t('Edit')}
            </DialogTrigger>
            <DialogContent initialFocus={field} className={scrollingDialog}>
                <DialogHeader>
                    <DialogTitle className="pr-8 leading-snug">{t('Edit your name')}</DialogTitle>
                </DialogHeader>
                {/* The dialog unmounts it when it closes, which forgets what was typed. */}
                <Form
                    action={`${place.path}/profile`}
                    method="put"
                    options={{ preserveScroll: true }}
                    onSuccess={() => setOpen(false)}
                    onError={() => field.current?.focus()}
                    className="flex flex-col gap-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <NameField ref={field} label={t('Your name')} error={errors.name} defaultValue={name} />
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>{t('Cancel')}</DialogClose>
                                <SubmitButton processing={processing}>{t('Save')}</SubmitButton>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
