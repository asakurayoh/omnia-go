import { cardList } from '@/lib/styles';

/** A list of labels, each above its value. */
export function Details({ items }: { items: { label: string; value: string }[] }) {
    return (
        <dl className={cardList}>
            {items.map(({ label, value }) => (
                <div key={label} className="flex flex-col gap-0.5 px-4 py-3">
                    <dt className="text-sm text-muted-foreground">{label}</dt>
                    <dd className="text-base font-medium break-all">{value}</dd>
                </div>
            ))}
        </dl>
    );
}
