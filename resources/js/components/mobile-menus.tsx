import { LogOutIcon, MenuIcon, UserIcon, XIcon } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { NavItem } from '@/components/nav-item';
import { NavLinks } from '@/components/nav-links';
import { Button } from '@/components/ui/button';
import { Sheet, SheetClose, SheetContent, SheetTitle, SheetTrigger } from '@/components/ui/sheet';
import { accountLinks, signOut } from '@/lib/account-items';
import { useTranslate } from '@/lib/translate';
import { useCurrentPath } from '@/lib/use-current-path';
import { cn } from '@/lib/utils';
import type { Place } from '@/types/place';

const iconButton =
    'size-9 hover:bg-foreground/[0.07] aria-expanded:bg-foreground/[0.07] dark:hover:bg-foreground/[0.07] dark:aria-expanded:bg-foreground/[0.07] [&_svg:not([class*=size-])]:size-5';

// The transparent border keeps the circle smaller than the area to touch.
const accountButton = 'rounded-full border-2 inset-ring inset-ring-foreground/20 dark:inset-ring-foreground/30';

const item = 'h-11 gap-2 text-base [&_svg]:size-4.5';

/** The buttons of the bar of small screens, which open the links and the account menu in side panels. */
export function MobileMenus({ place }: { place: Place }) {
    const t = useTranslate();
    const path = useCurrentPath();

    return (
        <>
            <Panel title={t('Menu')} icon={<MenuIcon />}>
                {(close) => <NavLinks place={place} onNavigate={close} className="text-base" linkClassName={item} />}
            </Panel>
            <Panel title={t('Your account')} icon={<UserIcon className="size-4.5" />} buttonClassName={accountButton}>
                {(close) => (
                    <div className="flex flex-col gap-1">
                        {accountLinks(place).map((link) => (
                            <NavItem
                                key={link.href}
                                {...link}
                                label={t(link.label)}
                                active={path === link.href}
                                onClick={close}
                                className={item}
                            />
                        ))}
                        <NavItem
                            label={t('Sign out')}
                            Icon={LogOutIcon}
                            onClick={() => {
                                close();
                                signOut(place);
                            }}
                            className={item}
                        />
                    </div>
                )}
            </Panel>
        </>
    );
}

/** A button of the bar and the panel that it opens from the right. */
function Panel({
    title,
    icon,
    buttonClassName,
    children,
}: {
    title: string;
    icon: ReactNode;
    buttonClassName?: string;
    children: (close: () => void) => ReactNode;
}) {
    const [open, setOpen] = useState(false);
    const t = useTranslate();

    return (
        <Sheet open={open} onOpenChange={setOpen}>
            <SheetTrigger
                render={
                    <Button
                        variant="ghost"
                        size="icon"
                        aria-label={title}
                        className={cn(iconButton, buttonClassName)}
                    />
                }
            >
                {icon}
            </SheetTrigger>
            <SheetContent
                showCloseButton={false}
                className="gap-2 data-[side=right]:w-72 data-[side=right]:max-w-[85%] data-[side=right]:sm:max-w-[85%] motion-reduce:transition-none"
            >
                {/* The title sits on the line of the logo, and the button where the one of the account is. */}
                <div className="flex h-13 shrink-0 items-start justify-between pr-[11px] pl-4">
                    <SheetTitle className="mt-[19px] leading-6">{title}</SheetTitle>
                    <SheetClose
                        render={
                            <Button
                                variant="ghost"
                                size="icon"
                                aria-label={t('Close')}
                                className={`mt-[13px] ${iconButton}`}
                            />
                        }
                    >
                        <XIcon />
                    </SheetClose>
                </div>
                <div className="-mt-1 overflow-y-auto px-4 pt-1 pb-4">{children(() => setOpen(false))}</div>
            </SheetContent>
        </Sheet>
    );
}
