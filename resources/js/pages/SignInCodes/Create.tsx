import { Form } from '@inertiajs/react';
import { useRef } from 'react';

import { FieldError } from '@/components/field-error';
import { SubmitButton } from '@/components/submit-button';
import { CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { SignInLayout } from '@/layouts/sign-in-layout';
import type { Place } from '@/types/place';

interface Props {
    place: Place;
}

export default function Create({ place }: Props) {
    const field = useRef<HTMLInputElement>(null);

    return (
        <SignInLayout place={place}>
            <CardHeader>
                <CardTitle>
                    <h1>Sign in</h1>
                </CardTitle>
                <CardDescription>We&apos;ll email you a code. No password needed.</CardDescription>
            </CardHeader>
            <CardContent>
                <Form
                    action={`${place.path}/sign-in`}
                    method="post"
                    onError={() => field.current?.focus()}
                    className="flex flex-col gap-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="flex flex-col gap-2">
                                <Label htmlFor="email">Email</Label>
                                <Input
                                    ref={field}
                                    id="email"
                                    name="email"
                                    type="email"
                                    autoComplete="email"
                                    placeholder="you@example.com"
                                    required
                                    autoFocus
                                    aria-invalid={errors.email !== undefined}
                                    aria-describedby={errors.email && 'email-error'}
                                    className="h-9"
                                />
                                <FieldError id="email-error" message={errors.email} />
                            </div>
                            <SubmitButton size="lg" processing={processing}>
                                Send the code
                            </SubmitButton>
                        </>
                    )}
                </Form>
            </CardContent>
        </SignInLayout>
    );
}
