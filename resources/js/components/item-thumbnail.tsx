import { typeIcon } from '@/lib/type-icons';
import { cn } from '@/lib/utils';

/** The picture of an item, which is the icon of its type. */
export function ItemThumbnail({ icon, className }: { icon: string; className?: string }) {
    const Icon = typeIcon(icon);

    return (
        <span
            aria-hidden
            className={cn(
                'flex shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground',
                className,
            )}
        >
            <Icon className="size-2/5" />
        </span>
    );
}
