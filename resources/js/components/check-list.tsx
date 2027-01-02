import type { ReactNode } from 'react';

import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { inOrder } from '@/lib/in-order';

interface Props<Item> {
    items: Item[];
    /** The IDs of the checked items. */
    checked: number[];
    /** Receives the IDs of the checked items, in the order of the list. */
    onChange: (ids: number[]) => void;
    invalid?: boolean;
    /** Why an item has to stay checked. Nothing when it can be unchecked. */
    locked?: (item: Item) => string | undefined;
    /** What a line says. */
    children: (item: Item) => ReactNode;
}

/** A list to choose any number of items from. It scrolls when it is long. */
export function CheckList<Item extends { id: number }>({
    items,
    checked,
    onChange,
    invalid,
    locked,
    children,
}: Props<Item>) {
    return (
        <div className="flex max-h-64 flex-col overflow-y-auto rounded-lg border p-1">
            {items.map((item) => {
                const reason = checked.includes(item.id) ? locked?.(item) : undefined;

                return (
                    <Label key={item.id} className="rounded-md px-2 py-2 hover:bg-muted">
                        <Checkbox
                            checked={checked.includes(item.id)}
                            disabled={reason !== undefined}
                            onCheckedChange={(add) =>
                                onChange(
                                    inOrder(
                                        items,
                                        add ? [...checked, item.id] : checked.filter((id) => id !== item.id),
                                    ),
                                )
                            }
                            aria-invalid={invalid}
                        />
                        {children(item)}
                        {reason && (
                            <span className="ml-auto text-right text-xs font-normal text-muted-foreground">
                                {reason}
                            </span>
                        )}
                    </Label>
                );
            })}
        </div>
    );
}
