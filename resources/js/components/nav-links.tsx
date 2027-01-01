import { HouseIcon, LayoutGridIcon } from 'lucide-react';

import { NavItem } from '@/components/nav-item';
import { useTranslate } from '@/lib/translate';
import { useCurrentPath } from '@/lib/use-current-path';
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
    const t = useTranslate();
    const path = useCurrentPath();
    const home = homePath(place);
    const links = [{ href: home, label: t('Home'), Icon: HouseIcon, active: path === home }];

    if (!place.isSpace) {
        const spaces = spacesPath(place);
        const active = path === spaces || path.startsWith(`${spaces}/`);
        links.push({ href: spaces, label: t('Spaces'), Icon: LayoutGridIcon, active });
    }

    return (
        <nav aria-label={t('Main')} className={cn('flex flex-col gap-1', className)}>
            {links.map((link) => (
                <NavItem key={link.href} {...link} onClick={onNavigate} className={linkClassName} />
            ))}
        </nav>
    );
}
