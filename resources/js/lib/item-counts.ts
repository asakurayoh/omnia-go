import { useLanguage, useTranslate } from '@/lib/translate';

/** Numbers of items by the ID of their type or of their collection. An ID without any is left out. */
export type ItemCounts = Record<number, number>;

export const totalOf = (counts: ItemCounts) => Object.values(counts).reduce((sum, count) => sum + count, 0);

/** Writes a number of items: alone, or with the word. */
export function useItemCount() {
    const t = useTranslate();
    const language = useLanguage();
    // `writtenCount` of `actions/item_type_effects.go` writes them the same way.
    const formatted = (count: number) => (language === 'fr' ? String(count) : count.toLocaleString('en-CA'));

    return {
        formatted,
        // French has no plural for zero: it gets its own words.
        counted: (count: number) =>
            count === 0 ? t('no items') : count === 1 ? t('1 item') : t(':count items', { count: formatted(count) }),
    };
}

/** Says why a `CheckList` can't drop the type or the collection with this ID: items would lose it. */
export function useLockedByItems(counts: ItemCounts = {}) {
    const t = useTranslate();
    const { formatted } = useItemCount();

    return ({ id }: { id: number }) => {
        const count = counts[id];
        if (!count) {
            return undefined;
        }

        return count === 1
            ? t("1 item: can't be removed")
            : t(":count items: can't be removed", { count: formatted(count) });
    };
}
