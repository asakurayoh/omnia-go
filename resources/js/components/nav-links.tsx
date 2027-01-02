import { usePage } from '@inertiajs/react';
import { HouseIcon, LayoutGridIcon, LibraryIcon, type LucideIcon, ShapesIcon } from 'lucide-react';
import { type ReactNode, useEffect, useId, useRef } from 'react';

import { NavItem } from '@/components/nav-item';
import { useTranslate } from '@/lib/translate';
import { typeIcon } from '@/lib/type-icons';
import { useCurrentPath } from '@/lib/use-current-path';
import { cn } from '@/lib/utils';
import { homePath, type Menu, type Place, spacesPath } from '@/types/place';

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
    // Only the pages of a space have it: see `places/menu.go`.
    const menu = usePage<{ menu?: Menu }>().props.menu;

    const nav = useRef<HTMLElement>(null);

    // Each page draws the menu again, from its top: a long one would hide the link of the page just opened.
    useEffect(() => {
        nav.current?.querySelector('[aria-current=page]')?.scrollIntoView({ block: 'nearest' });
    }, [path]);

    const link = (href: string, label: string, Icon: LucideIcon, active = path === href) => (
        <NavItem
            key={href}
            href={href}
            label={label}
            Icon={Icon}
            active={active}
            onClick={onNavigate}
            className={linkClassName}
        />
    );

    const spaces = spacesPath(place);

    return (
        <nav ref={nav} aria-label={t('Main')} className={cn('flex flex-col gap-1', className)}>
            {link(homePath(place), t('Home'), HouseIcon)}
            {!place.isSpace &&
                link(spaces, t('Spaces'), LayoutGridIcon, path === spaces || path.startsWith(`${spaces}/`))}
            {menu?.collections.map((collection) => (
                <Group
                    key={collection.id}
                    heading={collection.name}
                    headingClassName="py-1.5 font-semibold text-foreground"
                >
                    {collection.types.map((type) => (
                        <li key={type.id}>
                            {link(
                                `${place.path}/collections/${collection.id}/item-types/${type.id}`,
                                type.plural,
                                typeIcon(type.icon),
                            )}
                        </li>
                    ))}
                    {collection.types.length === 0 && (
                        <li className="px-2.5 py-1 text-muted-foreground">{t('No types')}</li>
                    )}
                </Group>
            ))}
            {menu?.hasTypes && (
                <Group heading={t('Organize')} headingClassName="pb-1 text-xs text-muted-foreground">
                    <li>{link(`${place.path}/collections`, t('Collections'), LibraryIcon)}</li>
                    <li>{link(`${place.path}/item-types`, t('Item types'), ShapesIcon)}</li>
                </Group>
            )}
        </nav>
    );
}

/** A heading and the list that it names. */
function Group({
    heading,
    headingClassName,
    children,
}: {
    heading: string;
    headingClassName: string;
    children: ReactNode;
}) {
    // The column and the panel of small screens can both be in the page.
    const id = useId();

    return (
        <div className="mt-3 flex shrink-0 flex-col">
            <h2 id={id} title={heading} className={cn('truncate px-2.5', headingClassName)}>
                {heading}
            </h2>
            <ul aria-labelledby={id} className="flex flex-col gap-1">
                {children}
            </ul>
        </div>
    );
}
