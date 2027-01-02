import { Accessibility } from '@dnd-kit/dom';
import { DragDropProvider, DragOverlay, useDroppable } from '@dnd-kit/react';
import { useSortable } from '@dnd-kit/react/sortable';
import { GripVerticalIcon, PencilIcon, PlusIcon, XIcon } from 'lucide-react';
import { createContext, type ComponentProps, type ReactNode, useContext, useRef, useState } from 'react';

import { type Field, fieldName } from '@/components/type-editor/draft';
import { sensors } from '@/components/sortable-list';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { type Text, useLanguage, useTranslate } from '@/lib/translate';
import { cn } from '@/lib/utils';

export interface Entry {
    field_id: string;
    before?: string;
    after?: string;
    muted?: boolean;
}

/** The pills of each zone. A field appears once in a board. */
type Lists<E, Zone extends string = string> = Record<Zone, E[]>;

type Direction = 'up' | 'down' | 'left' | 'right';

interface BoardContext {
    lists: Lists<Entry>;
    zones: Record<string, Text>;
    vertical: boolean;
    fields: Field[];
    add: (zone: string, fieldId: string) => void;
    remove: (zone: string, fieldId: string) => void;
    configure: (zone: string, fieldId: string) => void;
}

const Board = createContext<BoardContext | null>(null);

interface Props<Zone extends string, E extends Entry> {
    /** What each zone is called, in the order that the arrow keys go through them. */
    zones: Record<Zone, Text>;
    lists: Lists<E, Zone>;
    /** Whether the pills of a zone are one under the other. */
    vertical?: boolean;
    fields: Field[];
    /** The pill of a field that is added to a zone. */
    create: (fieldId: string) => E;
    onChange: (lists: Lists<E, Zone>) => void;
    onConfigure: (zone: Zone, entry: E) => void;
    /** The `PillZone`s, laid out as wanted. */
    children: ReactNode;
}

/**
 * Zones of fields that people fill from a menu, and rearrange by dragging pills between them, or with the keyboard.
 * While a pill is dragged, its place in the zones shows where it will land.
 */
export function PillBoard<Zone extends string, E extends Entry>({
    zones: named,
    lists: saved,
    vertical = false,
    fields,
    create,
    onChange,
    onConfigure,
    children,
}: Props<Zone, E>) {
    const t = useTranslate();
    const language = useLanguage();
    const zones: Record<string, Text> = named;
    const lists: Lists<E> = saved;
    const change = onChange as (lists: Lists<E>) => void;
    const [preview, setPreview] = useState<Lists<E>>();
    const shown = preview ?? lists;
    // What the events of a drag read between two renders.
    const current = useRef(shown);
    current.current = shown;
    const container = useRef<HTMLDivElement>(null);
    const ids = Object.keys(zones);

    const zoneOf = (id: string) => ids.find((zone) => current.current[zone].some((entry) => entry.field_id === id));

    /** The lists with the pill of the field in this zone, at this position. */
    function moved(from: Lists<E>, fieldId: string, zone: string, index: number): Lists<E> {
        const entry = ids.flatMap((id) => from[id]).find((other) => other.field_id === fieldId) ?? create(fieldId);
        const next = Object.fromEntries(ids.map((id) => [id, from[id].filter((other) => other.field_id !== fieldId)]));
        next[zone] = next[zone].toSpliced(index, 0, entry);

        return next;
    }

    function show(next: Lists<E>) {
        current.current = next;
        setPreview(next);
    }

    /** The arrows along a zone change the order, and the others change the zone. */
    function step(fieldId: string, direction: Direction) {
        const zone = zoneOf(fieldId);
        if (!zone) {
            return;
        }
        const along = vertical
            ? direction === 'up' || direction === 'down'
            : direction === 'left' || direction === 'right';
        const offset = direction === 'up' || direction === 'left' ? -1 : 1;
        const list = current.current[zone];

        if (along) {
            const index = list.findIndex((entry) => entry.field_id === fieldId) + offset;
            if (index >= 0 && index < list.length) {
                show(moved(current.current, fieldId, zone, index));

                return true;
            }
        } else {
            const other = ids[ids.indexOf(zone) + offset];
            if (other) {
                show(moved(current.current, fieldId, other, current.current[other].length));

                return true;
            }
        }
    }

    const pill = (fieldId: string) => container.current?.querySelector<HTMLElement>(`[data-pill="${fieldId}"]`);

    const position = (fieldId: string) => {
        const zone = zoneOf(fieldId) ?? ids[0];

        return {
            name: fieldName(fields, fieldId),
            zone: t(zones[zone]),
            position: current.current[zone].findIndex((entry) => entry.field_id === fieldId) + 1,
            total: current.current[zone].length,
        };
    };

    const context: BoardContext = {
        lists: shown,
        zones,
        vertical,
        fields,
        add: (zone, fieldId) => change(moved(lists, fieldId, zone, lists[zone].length)),
        remove: (zone, fieldId) =>
            change({ ...lists, [zone]: lists[zone].filter((entry) => entry.field_id !== fieldId) }),
        configure: (zone, fieldId) =>
            onConfigure(
                zone as Zone,
                lists[zone].find((entry) => entry.field_id === fieldId)!,
            ),
    };

    /** What screen readers say, in place of the English texts of the library. */
    const accessibility: NonNullable<ConstructorParameters<typeof Accessibility>[1]> = {
        screenReaderInstructions: {
            draggable: t(
                'To move a field, press the space bar. Use the arrow keys to move it within its zone or to another zone, then press the space bar again to drop it, or press Escape to cancel.',
            ),
        },
        announcements: {
            dragstart: ({ operation: { source } }) =>
                source ? t(':name picked up.', { name: position(String(source.id)).name }) : undefined,
            // The keyboard moves the dragged pill to its new place, which is when to say it.
            dragmove: ({ operation: { source }, to }) =>
                source && to
                    ? t(':name is in the :zone, at position :position of :total.', position(String(source.id)))
                    : undefined,
            dragend: ({ operation: { source }, canceled }) => {
                if (!source) {
                    return;
                }
                const at = position(String(source.id));

                return canceled
                    ? t('Move of :name cancelled.', at)
                    : t(':name is in the :zone, at position :position of :total.', at);
            },
        },
    };

    return (
        <DragDropProvider
            // The texts of screen readers are read once: another language needs another provider.
            key={language}
            sensors={sensors}
            plugins={(defaults) => [...defaults, Accessibility.configure(accessibility)]}
            onDragStart={() => show(lists)}
            onDragOver={({ operation }) => {
                const { source, target, activatorEvent } = operation;
                if (!source || !target || activatorEvent instanceof KeyboardEvent || source.id === target.id) {
                    return;
                }
                const id = String(source.id);
                const over = target.data.zone as string | undefined;
                if (over) {
                    if (zoneOf(id) !== over) {
                        show(moved(current.current, id, over, current.current[over].length));
                    }

                    return;
                }
                const zone = zoneOf(String(target.id));
                if (!zone) {
                    return;
                }
                let index = current.current[zone].findIndex((entry) => entry.field_id === target.id);
                // A pill from another zone goes after the one that it is past the middle of.
                const center = target.shape?.center;
                if (zone !== zoneOf(id) && center) {
                    const past = vertical
                        ? operation.position.current.y > center.y
                        : operation.position.current.x > center.x;
                    index += past ? 1 : 0;
                }
                show(moved(current.current, id, zone, index));
            }}
            onDragMove={(event, manager) => {
                const { source, activatorEvent } = event.operation;
                const { by } = event;
                if (!source || !by || !(activatorEvent instanceof KeyboardEvent)) {
                    return;
                }
                event.preventDefault();
                const id = String(source.id);
                const direction = by.x > 0 ? 'right' : by.x < 0 ? 'left' : by.y > 0 ? 'down' : 'up';
                if (!step(id, direction)) {
                    return;
                }
                // The dragged copy follows the pill to its new place, once rendered.
                requestAnimationFrame(() => {
                    const element = pill(id);
                    if (!element) {
                        return;
                    }
                    element.scrollIntoView({ block: 'nearest' });
                    const box = element.getBoundingClientRect();
                    manager.actions.move({ to: { x: box.x + box.width / 2, y: box.y + box.height / 2 } });
                });
            }}
            onDragEnd={({ canceled, operation: { source, activatorEvent } }) => {
                if (!canceled && preview) {
                    change(current.current);
                }
                setPreview(undefined);
                if (source && activatorEvent instanceof KeyboardEvent) {
                    const id = String(source.id);
                    requestAnimationFrame(() => pill(id)?.querySelector<HTMLElement>('[data-handle]')?.focus());
                }
            }}
        >
            <Board.Provider value={context}>
                <div ref={container} className="contents">
                    {children}
                </div>
            </Board.Provider>
            <DragOverlay>
                {(source) => {
                    const field = fields.find((other) => other.id === source.id);
                    const entry = Object.values(current.current)
                        .flat()
                        .find((other) => other.field_id === source.id);

                    return field && entry ? (
                        <div className={cn(pillClass(entry, vertical), 'h-full cursor-grabbing bg-card shadow-lg')}>
                            <span className="flex min-w-0 flex-1 items-center">
                                <PillText name={field.name} entry={entry} />
                            </span>
                            {[PencilIcon, XIcon].map((Icon, index) => (
                                <span key={index} className="flex w-8 shrink-0 items-center justify-center border-l">
                                    <Icon className="size-3.5" />
                                </span>
                            ))}
                        </div>
                    ) : null;
                }}
            </DragOverlay>
        </DragDropProvider>
    );
}

function useBoard() {
    const board = useContext(Board);
    if (!board) {
        throw new Error('A pill zone needs a PillBoard around it.');
    }

    return board;
}

/** A zone of the board: its label, its pills and the button that adds one of the fields that the board doesn't have. */
export function PillZone({ id, label, className, ...props }: ComponentProps<'div'> & { id: string; label: ReactNode }) {
    const t = useTranslate();
    const board = useBoard();
    // Below the pills, which win when the pointer is on one: `CollisionPriority.Low`.
    const { ref, isDropTarget } = useDroppable({ id: `zone:${id}`, data: { zone: id }, collisionPriority: 1 });
    const used = Object.values(board.lists).flatMap((list) => list.map((entry) => entry.field_id));
    const rest = board.fields.filter((field) => !used.includes(field.id));
    const zone = t(board.zones[id]);

    return (
        <div ref={ref} className={cn(className, isDropTarget && 'bg-primary/5')} {...props}>
            {label}
            <div
                className={cn(
                    'flex min-h-9 min-w-0 gap-1.5',
                    board.vertical ? 'flex-col items-stretch' : 'flex-wrap content-start items-center',
                )}
            >
                {board.lists[id].map((entry, index) => (
                    <Pill key={entry.field_id} zone={id} entry={entry} index={index} />
                ))}
                <DropdownMenu>
                    <DropdownMenuTrigger
                        disabled={rest.length === 0}
                        render={
                            <button
                                type="button"
                                aria-label={t('Add a field: :zone', { zone })}
                                title={rest.length === 0 ? t('All the fields are already placed') : undefined}
                                className="flex h-8 items-center gap-1 self-start rounded-full border border-dashed pr-3 pl-2 text-muted-foreground outline-none hover:border-muted-foreground hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-45 aria-expanded:text-foreground max-md:h-9"
                            />
                        }
                    >
                        <PlusIcon className="size-3.5" />
                        {t('Field')}
                    </DropdownMenuTrigger>
                    <DropdownMenuContent className="w-auto max-w-64 min-w-44">
                        {rest.map((field) => (
                            <DropdownMenuItem
                                key={field.id}
                                className="wrap-anywhere"
                                onClick={() => board.add(id, field.id)}
                            >
                                {field.name}
                            </DropdownMenuItem>
                        ))}
                    </DropdownMenuContent>
                </DropdownMenu>
            </div>
        </div>
    );
}

const pillClass = (entry: Entry, vertical: boolean) =>
    cn(
        'flex min-h-8 max-w-full items-stretch border bg-card font-medium',
        vertical ? 'rounded-md' : 'rounded-full',
        entry.muted && 'font-normal text-muted-foreground',
    );

/** What a pill says: the field, between the texts that go with it. */
function PillText({ name, entry }: { name: string; entry: Entry }) {
    const affix = (text?: string) =>
        text?.trim() && <span className="text-xs font-normal text-muted-foreground">{text.trim()}</span>;

    return (
        <span className="flex min-w-0 items-center gap-1.5 py-1 pr-2.5 pl-2 text-left wrap-anywhere">
            <GripVerticalIcon className="size-3.5 shrink-0 text-muted-foreground" />
            {affix(entry.before)}
            <span className="min-w-0">{name}</span>
            {affix(entry.after)}
        </span>
    );
}

function Pill({ zone, entry, index }: { zone: string; entry: Entry; index: number }) {
    const t = useTranslate();
    const board = useBoard();
    const name = fieldName(board.fields, entry.field_id);
    const { ref, handleRef, isDragSource } = useSortable({
        id: entry.field_id,
        index,
        group: zone,
        // The board moves the pills itself: none of the plugins of the sortable lists.
        plugins: [],
    });
    const action =
        'flex w-8 shrink-0 items-center justify-center border-l outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:ring-inset';

    return (
        <div
            ref={ref}
            data-pill={entry.field_id}
            className={cn(
                pillClass(entry, board.vertical),
                isDragSource && 'border-dashed border-primary bg-primary/10 opacity-60',
            )}
        >
            <button
                ref={handleRef}
                type="button"
                data-handle
                className={cn(
                    'flex min-w-0 cursor-grab touch-none items-center outline-none focus-visible:ring-3 focus-visible:ring-ring/50',
                    board.vertical ? 'flex-1 rounded-l-md' : 'rounded-l-full',
                )}
                aria-label={t('Move :name', { name })}
                aria-roledescription={t('sortable')}
            >
                <PillText name={name} entry={entry} />
            </button>
            <button
                type="button"
                className={action}
                aria-label={t('Configure :name', { name })}
                title={t('Configure')}
                onClick={() => board.configure(zone, entry.field_id)}
            >
                <PencilIcon className="size-3.5" />
            </button>
            <button
                type="button"
                className={cn(action, board.vertical ? 'rounded-r-md' : 'rounded-r-full')}
                aria-label={t('Remove :name', { name })}
                title={t('Remove')}
                onClick={() => board.remove(zone, entry.field_id)}
            >
                <XIcon className="size-3.5" />
            </button>
        </div>
    );
}
