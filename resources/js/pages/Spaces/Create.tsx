import { Form, Link } from '@inertiajs/react';
import { type ComponentProps, useState } from 'react';

import { BackLink } from '@/components/back-link';
import { FieldError } from '@/components/field-error';
import { LanguageControl } from '@/components/language-control';
import { SubmitButton } from '@/components/submit-button';
import { buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { PlaceLayout } from '@/layouts/place-layout';
import { suggestShortName } from '@/lib/short-name';
import { defaultLanguage, type Text, useTranslate } from '@/lib/translate';
import { cn } from '@/lib/utils';
import { type Place, spacesPath } from '@/types/place';

const accesses = [
    { value: 'internal', label: 'Internal', help: 'A page of this site. Nothing to set up.' },
    { value: 'subdomain', label: 'Subdomain', help: 'Its own address under this site.' },
    { value: 'domain', label: 'Domain', help: 'A domain you own and point to this server.' },
] as const satisfies { value: string; label: Text; help: Text }[];

type Access = (typeof accesses)[number]['value'];

const exampleDomain = 'collection.example.com';

interface Props {
    place: Place;
    /** The address of a space of each access, where `{name}` stands for its domain or its short name. */
    addresses: Record<Access, string>;
}

export default function Create({ place, addresses }: Props) {
    const [shortName, setShortName] = useState('');
    const [typedShortName, setTypedShortName] = useState(false);
    const [access, setAccess] = useState<Access>('internal');
    const [domain, setDomain] = useState('');
    const [language, setLanguage] = useState(defaultLanguage);
    const t = useTranslate();
    const typed = access === 'domain' ? domain : shortName;
    const example = access === 'domain' ? exampleDomain : t('short-name');

    function changeShortName(value: string) {
        setShortName(value);
        // Emptied, it follows the name again.
        setTypedShortName(value !== '');
    }

    return (
        <PlaceLayout place={place}>
            <div className="flex w-full max-w-xl flex-col gap-6">
                <div className="flex flex-col items-start gap-2">
                    <BackLink href={spacesPath(place)}>{t('Spaces')}</BackLink>
                    <h1 className="text-2xl font-semibold">{t('New space')}</h1>
                </div>
                <Form action={spacesPath(place)} method="post" className="flex flex-col gap-6">
                    {({ errors, processing }) => (
                        <>
                            <Field
                                name="name"
                                label={t('Name')}
                                error={errors.name}
                                autoFocus
                                onChange={(event) => {
                                    if (!typedShortName) {
                                        setShortName(suggestShortName(event.target.value));
                                    }
                                }}
                            />
                            <Field
                                name="short_name"
                                label={t('Short name')}
                                help={t('Lowercase letters, numbers and hyphens.')}
                                error={errors.short_name}
                                autoCapitalize="none"
                                autoCorrect="off"
                                spellCheck={false}
                                value={shortName}
                                onChange={(event) => changeShortName(event.target.value)}
                            />
                            <fieldset
                                className="flex flex-col"
                                aria-describedby={errors.access ? 'access-error' : undefined}
                            >
                                <legend className="mb-2 text-sm leading-none font-medium">{t('Access')}</legend>
                                <div className="grid gap-2 sm:grid-cols-3">
                                    {accesses.map(({ value, label, help }) => (
                                        <label
                                            key={value}
                                            className="flex cursor-pointer flex-col gap-1 rounded-lg border p-3 text-sm has-checked:border-primary has-checked:bg-muted has-focus-visible:ring-3 has-focus-visible:ring-ring/50"
                                        >
                                            <span className="flex items-center gap-2 font-medium">
                                                <input
                                                    type="radio"
                                                    name="access"
                                                    value={value}
                                                    checked={access === value}
                                                    onChange={() => setAccess(value)}
                                                    aria-label={t(label)}
                                                    aria-describedby={`access-${value}-help`}
                                                    className="accent-primary outline-none"
                                                />
                                                {t(label)}
                                            </span>
                                            <span id={`access-${value}-help`} className="text-muted-foreground">
                                                {t(help)}
                                            </span>
                                        </label>
                                    ))}
                                </div>
                                <FieldError id="access-error" message={errors.access} />
                            </fieldset>
                            {access === 'domain' && (
                                <Field
                                    name="domain"
                                    label={t('Domain')}
                                    help={t('Set up its DNS and HTTPS certificate before you create the space.')}
                                    error={errors.domain}
                                    placeholder={exampleDomain}
                                    inputMode="url"
                                    autoCapitalize="none"
                                    autoCorrect="off"
                                    spellCheck={false}
                                    value={domain}
                                    onChange={(event) => setDomain(event.target.value)}
                                />
                            )}
                            <div className="flex flex-col gap-2">
                                <p id="language-label" className="text-sm leading-none font-medium">
                                    {t('Language of the space')}
                                </p>
                                <LanguageControl
                                    value={language}
                                    onChange={setLanguage}
                                    labelledBy="language-label"
                                    className="sm:w-56"
                                />
                                <input type="hidden" name="language" value={language} />
                                <FieldError id="language-error" message={errors.language} />
                            </div>
                            <Field
                                name="owner_email"
                                label={t("Owner's email")}
                                type="email"
                                help={t("They'll get a link to sign in to their space.")}
                                error={errors.owner_email}
                            />
                            <div className="rounded-lg bg-muted p-3 text-sm">
                                <p className="text-muted-foreground">{t('Address of the space')}</p>
                                <p className="font-medium break-all">
                                    {addresses[access].replace('{name}', () => typed.trim().toLowerCase() || example)}
                                </p>
                            </div>
                            <p className="text-sm text-muted-foreground">
                                {t("The short name and the access can't be changed later.")}
                            </p>
                            <div className="flex gap-2">
                                <SubmitButton processing={processing}>{t('Create and send the link')}</SubmitButton>
                                <Link href={spacesPath(place)} className={cn(buttonVariants({ variant: 'outline' }))}>
                                    {t('Cancel')}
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
