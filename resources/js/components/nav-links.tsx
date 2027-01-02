import { usePage } from '@inertiajs/react';
import { HouseIcon, LayoutGridIcon, LibraryIcon, type LucideIcon, ShapesIcon } from 'lucide-react';
import { type ReactNode, useEffect, useId, useRef } from 'react';

import { type NavCount, NavItem } from '@/components/nav-item';
import { useItemCount } from '@/lib/item-counts';
import { useTranslate } from '@/lib/translate';
import { typeIcon } from '@/lib/type-icons';
import { useCurrentPath } from '@/lib/use-current-path';
import { cn } from '@/lib/utils';
import { collectionPath, collectionTypePath, homePath, type Menu, type Place, spacesPath } from '@/types/place';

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
    const { formatted, counted } = useItemCount();
    const path = useCurrentPath();
    // Only the pages of a space have it: see `places/menu.go`.
    const menu = usePage<{ menu?: Menu }>().props.menu;

    const nav = useRef<HTMLElement>(null);

    // Each page draws the menu again, from its top: a long one would hide the link of the page just opened.
    useEffect(() => {
        nav.current?.querySelector('[aria-current=page]')?.scrollIntoView({ block: 'nearest' });
    }, [path]);

    // The slash keeps the address of type 1 from matching the one of type 12.
    const isUnder = (href: string) => path === href || path.startsWith(`${href}/`);

    const link = (href: string, label: string, Icon: LucideIcon, active = path === href, count?: NavCount) => (
        <NavItem
            key={href}
            href={href}
            label={label}
            Icon={Icon}
            active={active}
            count={count}
            onClick={onNavigate}
            className={linkClassName}
        />
    );

    const spaces = spacesPath(place);

    return (
        <nav ref={nav} aria-label={t('Main')} className={cn('flex flex-col gap-1', className)}>
            {link(homePath(place), t('Home'), HouseIcon)}
            {!place.isSpace && link(spaces, t('Spaces'), LayoutGridIcon, isUnder(spaces))}
            {menu?.collections.map((collection) => (
                <Group
                    key={collection.id}
                    heading={
                        <NavItem
                            href={collectionPath(place, collection.id)}
                            label={collection.name}
                            active={path === collectionPath(place, collection.id)}
                            onClick={onNavigate}
                            className={cn(linkClassName, 'font-semibold text-foreground')}
                        />
                    }
                >
                    {collection.types.map((type) => {
                        const href = collectionTypePath(place, collection.id, type.id);

                        return (
                            <li key={type.id}>
                                {link(href, type.plural, typeIcon(type.icon), isUnder(href), {
                                    shown: formatted(type.count),
                                    label: counted(type.count),
                                })}
                            </li>
                        );
                    })}
                </Group>
            ))}
            {menu?.canOrganize && (
                <Group heading={<span className="px-2.5 pb-1 text-xs text-muted-foreground">{t('Organize')}</span>}>
                    <li>{link(`${place.path}/collections`, t('Collections'), LibraryIcon)}</li>
                    <li>{link(`${place.path}/item-types`, t('Item types'), ShapesIcon)}</li>
                </Group>
            )}
        </nav>
    );
}

/** A heading and the list that it names. */
function Group({ heading, children }: { heading: ReactNode; children: ReactNode }) {
    // The column and the panel of small screens can both be in the page.
    const id = useId();

    return (
        <div className="mt-3 flex shrink-0 flex-col">
            <h2 id={id} className="flex flex-col">
                {heading}
            </h2>
            <ul aria-labelledby={id} className="flex flex-col gap-1">
                {children}
            </ul>
        </div>
    );
}
