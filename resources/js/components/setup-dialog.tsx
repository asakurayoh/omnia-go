import { Form } from '@inertiajs/react';
import { useRef, useState } from 'react';

import { LanguageField } from '@/components/language-field';
import { NameField } from '@/components/name-field';
import { SubmitButton } from '@/components/submit-button';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { signOut } from '@/lib/account-items';
import { scrollingDialog } from '@/lib/styles';
import { translate, translateMessage, type Text, useLanguage } from '@/lib/translate';
import { cn } from '@/lib/utils';
import type { Place, Setup } from '@/types/place';

/** Asks what is missing at the first sign-in in a place. Only the answers, or signing out, close it. */
export function SetupDialog({ place, setup }: { place: Place; setup: Setup }) {
    const field = useRef<HTMLInputElement>(null);
    // Every text of the dialog follows the choice, before it is saved.
    const saved = useLanguage();
    const [language, setLanguage] = useState(saved);
    // The devtools can change the saved one meanwhile.
    const [previous, setPrevious] = useState(saved);
    if (saved !== previous) {
        setPrevious(saved);
        setLanguage(saved);
    }
    const t = (text: Text) => translate(language, text);
    const error = (message?: string) => message && translateMessage(language, message);

    return (
        // Without a handler, Escape and a click outside can't close it.
        <Dialog open>
            <DialogContent
                lang={language}
                showCloseButton={false}
                // Without the name field, the first control takes the focus.
                initialFocus={setup.name ? field : undefined}
                className={cn(scrollingDialog, 'gap-5 p-6')}
            >
                <DialogHeader>
                    <DialogTitle className="leading-snug">{t('Welcome to Omnia')}</DialogTitle>
                    <DialogDescription>
                        {t(place.isSpace ? 'Finish setting up your space.' : 'Finish setting up the Atrium.')}
                    </DialogDescription>
                </DialogHeader>
                <Form
                    action={`${place.path}/setup`}
                    method="post"
                    onError={() => field.current?.focus()}
                    className="flex flex-col gap-5"
                >
                    {({ errors, processing }) => (
                        <>
                            {setup.name && <NameField ref={field} label={t('Your name')} error={error(errors.name)} />}
                            {setup.language && (
                                <LanguageField
                                    label={t(place.isSpace ? 'Language of the space' : 'Language of the Atrium')}
                                    error={error(errors.language)}
                                    value={language}
                                    onChange={setLanguage}
                                />
                            )}
                            <div className="flex flex-col gap-2">
                                <SubmitButton size="lg" processing={processing}>
                                    {t('Finish')}
                                </SubmitButton>
                                {/* The dialog covers the account menu. */}
                                <Button
                                    type="button"
                                    variant="link"
                                    className="-mb-4 self-center text-muted-foreground"
                                    onClick={() => signOut(place)}
                                >
                                    {t('Sign out')}
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
