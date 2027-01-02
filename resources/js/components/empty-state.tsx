import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';

/** What a page shows in place of a list that has nothing. */
export function EmptyState({
    icon: Icon,
    title,
    description,
    children,
}: {
    icon: LucideIcon;
    title: string;
    description?: string;
    /** What to do about it. */
    children?: ReactNode;
}) {
    return (
        <div className="flex flex-col items-center gap-4 rounded-xl border border-dashed px-6 py-16 text-center">
            <div className="flex size-10 items-center justify-center rounded-lg bg-muted">
                <Icon className="size-5 text-muted-foreground" />
            </div>
            <div className="flex flex-col gap-1">
                <h2 className="font-medium">{title}</h2>
                {description && <p className="text-sm text-muted-foreground">{description}</p>}
            </div>
            {children}
        </div>
    );
}
