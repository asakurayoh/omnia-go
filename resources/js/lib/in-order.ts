/** The IDs in the order of the items that have them, without the others: checking a box again then changes nothing. */
export function inOrder(items: { id: number }[], ids: number[]): number[] {
    return items.map((item) => item.id).filter((id) => ids.includes(id));
}
