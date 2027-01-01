import type { ReactNode } from 'react';

import { cardList } from '@/lib/styles';

interface Item {
    label: string;
    value: string;
    /** What acts on the value, at the right of its row. */
    action?: ReactNode;
}

/** A list of labels, each above its value. */
export function Details({ items }: { items: Item[] }) {
    return (
        <dl className={cardList}>
            {items.map(({ label, value, action }) => (
                <div key={label} className="grid grid-cols-[minmax(0,1fr)] items-center gap-x-3 gap-y-0.5 px-4 py-3">
                    <dt className="text-sm text-muted-foreground">{label}</dt>
                    <dd className="text-base font-medium wrap-anywhere">{value}</dd>
                    {action && <dd className="col-start-2 row-span-2 row-start-1">{action}</dd>}
                </div>
            ))}
        </dl>
    );
}
