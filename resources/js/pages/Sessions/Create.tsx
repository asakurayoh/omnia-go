import { Form, Link, usePage } from '@inertiajs/react';
import { useRef, useState } from 'react';

import { FieldError } from '@/components/field-error';
import { SubmitButton } from '@/components/submit-button';
import { Translated } from '@/components/translated';
import { buttonVariants } from '@/components/ui/button';
import { CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { InputOTP, InputOTPGroup, InputOTPSlot } from '@/components/ui/input-otp';
import { Label } from '@/components/ui/label';
import { Toaster } from '@/components/ui/sonner';
import { SignInLayout } from '@/layouts/sign-in-layout';
import { toast } from '@/lib/toast';
import { useTranslate } from '@/lib/translate';
import { cn } from '@/lib/utils';
import type { Place } from '@/types/place';

interface Props {
    place: Place;
    email: string;
    code: {
        characters: string;
        length: number;
        minutes: number;
    };
}

export default function Create({ place, email, code }: Props) {
    const { errors } = usePage().props;
    const t = useTranslate();
    const error = errors.code ?? errors.email;
    const [typed, setTyped] = useState('');
    const field = useRef<HTMLInputElement>(null);

    function focusField() {
        field.current?.focus();
    }

    function startOver() {
        setTyped('');
        focusField();
        toast.success(t('If this email has access, a new code is on its way.'));
    }

    return (
        <>
            <SignInLayout place={place}>
                <CardHeader>
                    <CardTitle>
                        <h1>{t('Check your email')}</h1>
                    </CardTitle>
                    <CardDescription id="code-help">
                        <Translated
                            text="If :email has access, a code is on its way. It works for :minutes minutes."
                            values={{
                                email: <span className="font-medium break-words text-foreground">{email}</span>,
                                minutes: code.minutes,
                            }}
                        />
                    </CardDescription>
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                    <Form
                        action={`${place.path}/sign-in/code`}
                        method="post"
                        onError={focusField}
                        className="flex flex-col gap-4"
                    >
                        {({ processing }) => (
                            <>
                                <div className="flex flex-col gap-2">
                                    <Label htmlFor="code">{t('Code')}</Label>
                                    <InputOTP
                                        ref={field}
                                        id="code"
                                        name="code"
                                        maxLength={code.length}
                                        pattern={`^[${code.characters}${code.characters.toLowerCase()}]*$`}
                                        pasteTransformer={(pasted) => pasted.replace(/\s/g, '')}
                                        inputMode="text"
                                        autoCapitalize="characters"
                                        required
                                        autoFocus
                                        aria-invalid={errors.code !== undefined}
                                        aria-describedby={error ? 'code-error code-help' : 'code-help'}
                                        value={typed}
                                        onChange={(value) => setTyped(value.toUpperCase())}
                                        containerClassName="w-full"
                                    >
                                        <InputOTPGroup className="w-full">
                                            {Array.from({ length: code.length }, (_, index) => (
                                                <InputOTPSlot
                                                    key={index}
                                                    index={index}
                                                    aria-invalid={errors.code !== undefined}
                                                    className="h-11 flex-1 text-lg font-medium"
                                                />
                                            ))}
                                        </InputOTPGroup>
                                    </InputOTP>
                                    <FieldError id="code-error" message={error} />
                                </div>
                                <SubmitButton size="lg" processing={processing}>
                                    {t('Sign in')}
                                </SubmitButton>
                            </>
                        )}
                    </Form>
                    <div className="flex justify-between">
                        <Link
                            href={`${place.path}/sign-in`}
                            className={cn(buttonVariants({ variant: 'link' }), 'px-0')}
                        >
                            {t('Use another email')}
                        </Link>
                        <Form action={`${place.path}/sign-in`} method="post" onError={focusField} onSuccess={startOver}>
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="email" value={email} />
                                    <SubmitButton variant="link" className="px-0" processing={processing}>
                                        {t('Send a new code')}
                                    </SubmitButton>
                                </>
                            )}
                        </Form>
                    </div>
                </CardContent>
            </SignInLayout>
            <Toaster />
        </>
    );
}
