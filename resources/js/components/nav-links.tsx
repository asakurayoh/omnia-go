import { Link, usePage } from '@inertiajs/react';
import { HouseIcon, LayoutGridIcon } from 'lucide-react';

import { cn } from '@/lib/utils';
import { homePath, type Place, spacesPath } from '@/types/place';

/** The links to the parts of a place, with the one of the current page marked. */
export function NavLinks({
    place,
    className,
    linkClassName,
    onNavigate,
}: {
    place: Place;
    className?: string;
    linkClassName?: string;
    onNavigate?: () => void;
}) {
    const path = usePage().url.split(/[?#]/)[0] ?? '';
    const home = homePath(place);
    const links = [{ href: home, label: 'Home', Icon: HouseIcon, active: path === home }];

    if (!place.isSpace) {
        const spaces = spacesPath(place);
        const active = path === spaces || path.startsWith(`${spaces}/`);
        links.push({ href: spaces, label: 'Spaces', Icon: LayoutGridIcon, active });
    }

    return (
        <nav aria-label="Main" className={cn('flex flex-col gap-1', className)}>
            {links.map(({ href, label, Icon, active }) => (
                <Link
                    key={href}
                    href={href}
                    onClick={onNavigate}
                    aria-current={active ? 'page' : undefined}
                    className={cn(
                        'flex shrink-0 items-center rounded-lg px-2.5 outline-none focus-visible:ring-3 focus-visible:ring-ring/50',
                        active
                            ? 'bg-foreground/[0.07] font-medium'
                            : 'text-muted-foreground hover:bg-foreground/[0.04] hover:text-foreground',
                        linkClassName,
                    )}
                >
                    <Icon />
                    {label}
                </Link>
            ))}
        </nav>
    );
}
