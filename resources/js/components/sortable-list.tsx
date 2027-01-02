import { Accessibility, Feedback, PointerActivationConstraints } from '@dnd-kit/dom';
import { DragDropProvider, KeyboardSensor, PointerSensor } from '@dnd-kit/react';
import { isSortable, useSortable } from '@dnd-kit/react/sortable';
import { GripVerticalIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { Button } from '@/components/ui/button';
import { translate, useLanguage, useTranslate } from '@/lib/translate';
import { cn } from '@/lib/utils';

// On the handle, which nothing else uses, a drag starts as soon as the pointer moves, on touch screens too.
export const sensors = [
    PointerSensor.configure({ activationConstraints: [new PointerActivationConstraints.Distance({ value: 5 })] }),
    KeyboardSensor,
];

interface Props<Item> {
    items: Item[];
    /** What the handle and the announcements call an item. */
    label: (item: Item) => string;
    /** Receives the items in their new order. */
    onReorder: (items: Item[]) => void;
    /** The content of a row. */
    children: (item: Item) => ReactNode;
    className?: string;
    itemClassName?: string;
}

/** A list that people put in order, by dragging a handle or with the keyboard, when it has two items or more. */
export function SortableList<Item extends { id: number | string }>({
    items,
    label,
    onReorder,
    children,
    className,
    itemClassName,
}: Props<Item>) {
    const language = useLanguage();

    return (
        <DragDropProvider
            // The texts of screen readers are read once: another language needs another provider.
            key={language}
            sensors={sensors}
            plugins={(defaults) => [
                ...defaults,
                // The copy that stays in the list, where the item will land.
                Feedback.configure({ feedback: 'clone' }),
                Accessibility.configure(accessibility(language)),
            ]}
            onDragEnd={({ canceled, operation: { source } }) => {
                if (canceled || !isSortable(source) || source.initialIndex === source.index) {
                    return;
                }

                const reordered = [...items];
                reordered.splice(source.index, 0, ...reordered.splice(source.initialIndex, 1));
                onReorder(reordered);
            }}
        >
            <ul className={className}>
                {items.map((item, index) => (
                    <Row
                        key={item.id}
                        id={item.id}
                        index={index}
                        total={items.length}
                        name={label(item)}
                        className={itemClassName}
                    >
                        {children(item)}
                    </Row>
                ))}
            </ul>
        </DragDropProvider>
    );
}

function Row({
    id,
    index,
    total,
    name,
    className,
    children,
}: {
    id: number | string;
    index: number;
    total: number;
    name: string;
    className?: string;
    children: ReactNode;
}) {
    const t = useTranslate();
    const sortable = total > 1;
    const { ref, handleRef } = useSortable({ id, index, data: { name, total }, disabled: !sortable });

    return (
        <li
            ref={ref}
            className={cn(
                'flex items-center gap-2 p-3',
                'data-dnd-dragging:rounded-xl data-dnd-dragging:bg-card data-dnd-dragging:shadow-lg data-dnd-dragging:ring-1 data-dnd-dragging:ring-foreground/10',
                'data-dnd-placeholder:opacity-40',
                className,
            )}
        >
            {sortable && (
                <Button
                    ref={handleRef}
                    variant="ghost"
                    size="icon-sm"
                    className="cursor-grab touch-none text-muted-foreground"
                    aria-label={t('Move :name', { name })}
                    aria-roledescription={t('sortable')}
                >
                    <GripVerticalIcon />
                </Button>
            )}
            {children}
        </li>
    );
}

/** What screen readers say, in place of the English texts of the library. */
function accessibility(
    language: ReturnType<typeof useLanguage>,
): NonNullable<ConstructorParameters<typeof Accessibility>[1]> {
    const at = (index: number, data: Record<string, unknown>) => ({
        name: String(data.name),
        position: index + 1,
        total: Number(data.total),
    });

    return {
        screenReaderInstructions: {
            draggable: translate(
                language,
                'To move an item, press the space bar. Use the up and down arrow keys, then press the space bar again to drop it, or press Escape to cancel.',
            ),
        },
        announcements: {
            dragstart: ({ operation: { source } }) =>
                source ? translate(language, ':name picked up.', { name: String(source.data.name) }) : undefined,
            dragover: ({ operation: { source } }) =>
                isSortable(source)
                    ? translate(language, ':name is at position :position of :total.', at(source.index, source.data))
                    : undefined,
            dragend: ({ operation: { source }, canceled }) => {
                if (!isSortable(source)) {
                    return;
                }

                return canceled
                    ? translate(language, 'Move of :name cancelled.', { name: String(source.data.name) })
                    : translate(
                          language,
                          ':name dropped at position :position of :total.',
                          at(source.index, source.data),
                      );
            },
        },
    };
}
