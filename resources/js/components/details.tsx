import { Fragment } from 'react';

import { Card, CardContent } from '@/components/ui/card';

/** A card of labels, each with its value. */
export function Details({ items }: { items: { label: string; value: string }[] }) {
    return (
        <Card>
            <CardContent>
                <dl className="grid gap-4 sm:grid-cols-[10rem_1fr]">
                    {items.map(({ label, value }) => (
                        <Fragment key={label}>
                            <dt className="text-muted-foreground">{label}</dt>
                            <dd className="-mt-3 font-medium break-all sm:mt-0">{value}</dd>
                        </Fragment>
                    ))}
                </dl>
            </CardContent>
        </Card>
    );
}
