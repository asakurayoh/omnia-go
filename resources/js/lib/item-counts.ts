import { useTranslate } from '@/lib/translate';

/** Numbers of items by the ID of their type or of their collection. An ID without any is left out. */
export type ItemCounts = Record<number, number>;

export const totalOf = (counts: ItemCounts) => Object.values(counts).reduce((sum, count) => sum + count, 0);

/** Says why a `CheckList` can't drop the type or the collection with this ID: items would lose it. */
export function useLockedByItems(counts: ItemCounts = {}) {
    const t = useTranslate();

    return ({ id }: { id: number }) => {
        const count = counts[id];
        if (!count) {
            return undefined;
        }

        return count === 1 ? t("1 item: can't be removed") : t(":count items: can't be removed", { count });
    };
}
