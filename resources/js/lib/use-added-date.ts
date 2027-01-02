import { useLanguage, useTranslate } from '@/lib/translate';

const dayLength = 24 * 60 * 60 * 1000;

/** How many calendar days ago it was, where the device is. Yesterday evening is one day ago, even by an hour. */
function daysSince(date: Date) {
    const now = new Date();
    const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
    const day = new Date(date.getFullYear(), date.getMonth(), date.getDate());

    // Rounded, as the day when the clocks change is an hour shorter or longer.
    return Math.round((today.getTime() - day.getTime()) / dayLength);
}

/** Says when something was added: in days for a month, then with the date. */
export function useAddedDate() {
    const t = useTranslate();
    const language = useLanguage();

    return (addedAt: string) => {
        const date = new Date(addedAt);
        const days = daysSince(date);

        // The clock of the device can be late.
        if (days <= 0) {
            return t('Added today');
        }
        if (days === 1) {
            return t('Added yesterday');
        }
        if (days <= 30) {
            return t('Added :count days ago', { count: days });
        }

        const written = date.toLocaleDateString(language === 'fr' ? 'fr-CA' : 'en-CA', { dateStyle: 'long' });

        return t('Added on :date', { date: language === 'fr' ? written.replace(/^1 /, '1er ') : written });
    };
}
