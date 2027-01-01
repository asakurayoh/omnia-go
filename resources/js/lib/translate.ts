import { usePage } from '@inertiajs/react';

// The same file as the one of the Go code, whose keys are the English texts: see docs/languages.md.
import french from '../../../lang/fr.json';

export type Language = 'en' | 'fr';

/** The language of the places where none was chosen: `DefaultLanguage` of `models/language.go`. */
export const defaultLanguage: Language = 'fr';

/** The languages in the order that people choose from, each named in itself. */
export const languages: { value: Language; label: string }[] = [
    { value: 'en', label: 'English' },
    { value: 'fr', label: 'Français' },
];

type French = typeof french;

/** A text that `lang/fr.json` translates, apart from those with plural forms. */
export type Text = { [Key in keyof French]: French[Key] extends string ? Key : never }[keyof French];

type Values = Record<string, string | number>;

/** Translates the English text into the language, and fills in its `:name` placeholders, as `lang.Get` does. */
export function translate(language: Language, text: Text, values: Values = {}): string {
    const translated: string = language === 'fr' ? french[text] : text;

    return translated.replace(/:(\w+)/g, (placeholder, name: string) =>
        Object.hasOwn(values, name) ? String(values[name]) : placeholder,
    );
}

/** Translates a text that the server chose, which stays as it is without a translation. */
export function translateMessage(language: Language, message: string): string {
    return Object.hasOwn(french, message) && typeof french[message as keyof French] === 'string'
        ? translate(language, message as Text)
        : message;
}

/** The language of the current page, which is the one of its place. */
export function useLanguage(): Language {
    return usePage<{ locale: Language }>().props.locale;
}

/** `translate` in the language of the current page. */
export function useTranslate() {
    const language = useLanguage();

    return (text: Text, values?: Values) => translate(language, text, values);
}
