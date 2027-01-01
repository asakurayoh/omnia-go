import { Form, Link } from '@inertiajs/react';
import { type ComponentProps, useState } from 'react';

import { BackLink } from '@/components/back-link';
import { FieldError } from '@/components/field-error';
import { SubmitButton } from '@/components/submit-button';
import { buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { PlaceLayout } from '@/layouts/place-layout';
import { cn } from '@/lib/utils';
import type { Place } from '@/types/place';

interface Props {
    place: Place;
    addressPrefix: string;
}

export default function Create({ place, addressPrefix }: Props) {
    const [shortName, setShortName] = useState('');

    return (
        <PlaceLayout place={place}>
            <div className="flex w-full max-w-xl flex-col gap-6">
                <div className="flex flex-col items-start gap-2">
                    <BackLink href={place.path}>{place.label}</BackLink>
                    <h1 className="text-2xl font-semibold">New space</h1>
                </div>
                <Form action={`${place.path}/spaces`} method="post" className="flex flex-col gap-6">
                    {({ errors, processing }) => (
                        <>
                            <Field name="name" label="Name" error={errors.name} autoFocus />
                            <Field
                                name="short_name"
                                label="Short name"
                                help="Lowercase letters, numbers and hyphens."
                                error={errors.short_name}
                                autoCapitalize="none"
                                autoCorrect="off"
                                spellCheck={false}
                                value={shortName}
                                onChange={(event) => setShortName(event.target.value)}
                            />
                            <Field
                                name="owner_email"
                                label="Owner's email"
                                type="email"
                                help="They'll get a link to sign in to their space."
                                error={errors.owner_email}
                            />
                            <div className="rounded-lg bg-muted p-3 text-sm">
                                <p className="text-muted-foreground">Address of the space</p>
                                <p className="font-medium break-all">
                                    {addressPrefix}
                                    {shortName.trim().toLowerCase()}
                                </p>
                            </div>
                            <p className="text-sm text-muted-foreground">The short name can&apos;t be changed later.</p>
                            <div className="flex gap-2">
                                <SubmitButton processing={processing}>Create and send the link</SubmitButton>
                                <Link href={place.path} className={cn(buttonVariants({ variant: 'outline' }))}>
                                    Cancel
                                </Link>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </PlaceLayout>
    );
}

/** A required input with its label, its help text and its error. */
function Field({
    name,
    label,
    help,
    error,
    ...props
}: ComponentProps<typeof Input> & { name: string; label: string; help?: string; error?: string }) {
    const describedBy = [error && `${name}-error`, help && `${name}-help`].filter(Boolean).join(' ');

    return (
        <div className="flex flex-col gap-2">
            <Label htmlFor={name}>{label}</Label>
            <Input
                id={name}
                name={name}
                required
                aria-invalid={error !== undefined}
                aria-describedby={describedBy || undefined}
                {...props}
            />
            <FieldError id={`${name}-error`} message={error} />
            {help && (
                <p id={`${name}-help`} className="text-sm text-muted-foreground">
                    {help}
                </p>
            )}
        </div>
    );
}
