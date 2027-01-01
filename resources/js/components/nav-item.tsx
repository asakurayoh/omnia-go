import { Link } from '@inertiajs/react';
import type { LucideIcon } from 'lucide-react';

import { cn } from '@/lib/utils';

interface Props {
    label: string;
    Icon: LucideIcon;
    /** The page that it leads to. Without one, it is a button. */
    href?: string;
    /** Whether it leads to the current page, or to a page above it. */
    active?: boolean;
    onClick?: () => void;
    className?: string;
}

/** A line of the navigation: a link, or an action such as signing out. */
export function NavItem({ label, Icon, href, active = false, onClick, className }: Props) {
    const style = cn(
        'flex shrink-0 items-center rounded-lg px-2.5 outline-none focus-visible:ring-3 focus-visible:ring-ring/50',
        active
            ? 'bg-foreground/[0.07] font-medium'
            : 'text-muted-foreground hover:bg-foreground/[0.04] hover:text-foreground',
        className,
    );

    if (href === undefined) {
        return (
            <button type="button" onClick={onClick} className={style}>
                <Icon />
                {label}
            </button>
        );
    }

    return (
        <Link href={href} onClick={onClick} aria-current={active ? 'page' : undefined} className={style}>
            <Icon />
            {label}
        </Link>
    );
}
