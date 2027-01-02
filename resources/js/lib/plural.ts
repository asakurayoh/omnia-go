import type { Language } from '@/lib/translate';

/**
 * The plural to suggest for the name of a thing. French changes the first word, as in "carte postale", and English the
 * last one, as in "comic book". People can correct it.
 */
export function suggestedPlural(name: string, language: Language): string {
    const words = name.split(' ');
    const index = language === 'fr' ? 0 : words.length - 1;
    words[index] = (language === 'fr' ? french : english)(words[index]);

    return words.join(' ');
}

function french(word: string): string {
    if (word === '' || /[sxz]$/i.test(word)) {
        return word;
    }
    if (/(eau|eu)$/i.test(word)) {
        return `${word}x`;
    }

    return /al$/i.test(word) ? `${word.slice(0, -2)}aux` : `${word}s`;
}

function english(word: string): string {
    if (word === '') {
        return word;
    }
    if (/(s|x|z|ch|sh)$/i.test(word)) {
        return `${word}es`;
    }

    return /[^aeiou]y$/i.test(word) ? `${word.slice(0, -1)}ies` : `${word}s`;
}
