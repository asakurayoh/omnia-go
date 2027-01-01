import { Link } from '@inertiajs/react';
import { LogOutIcon, MenuIcon, UserIcon, XIcon } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { accountLinks, signOut } from '@/lib/account-items';
import { NavLinks } from '@/components/nav-links';
import { Button } from '@/components/ui/button';
import { Sheet, SheetClose, SheetContent, SheetTitle, SheetTrigger } from '@/components/ui/sheet';
import { Wordmark } from '@/components/wordmark';
import { useHidingBar } from '@/lib/use-hiding-bar';
import type { Place } from '@/types/place';

const iconButton =
    'size-9 hover:bg-foreground/[0.07] aria-expanded:bg-foreground/[0.07] dark:hover:bg-foreground/[0.07] dark:aria-expanded:bg-foreground/[0.07] [&_svg:not([class*=size-])]:size-5';

const item =
    'flex h-11 shrink-0 items-center gap-2 rounded-lg px-2.5 text-base outline-none focus-visible:ring-3 focus-visible:ring-ring/50 [&_svg]:size-4.5';

/** The bar at the top of small screens, whose buttons open the links and the account menu in side panels. */
export function MobileBar({ place }: { place: Place }) {
    const { ref, show } = useHidingBar<HTMLElement>();

    return (
        <header
            ref={ref}
            onFocus={show}
            className="fixed inset-x-0 top-0 z-30 flex h-13 items-start justify-between bg-muted px-[11px] data-covering:shadow-[0_3px_12px_rgb(0_0_0/0.16)] motion-safe:data-sliding:transition-transform motion-safe:data-sliding:duration-200 motion-safe:data-sliding:ease-out md:hidden dark:bg-sidebar dark:data-covering:shadow-[0_3px_12px_rgb(0_0_0/0.9)]"
        >
            <Wordmark className="mt-2.5 h-8 w-[64.7px]" />
            <div className="mt-[11px] flex gap-1">
                <Panel title="Menu" icon={<MenuIcon />}>
                    {(close) => <NavLinks place={place} onNavigate={close} linkClassName={item} />}
                </Panel>
                <Panel title="Your account" icon={<UserIcon />}>
                    {(close) => (
                        <div className="flex flex-col gap-1">
                            {accountLinks(place).map(({ href, label, Icon }) => (
                                <Link key={href} href={href} onClick={close} className={item}>
                                    <Icon />
                                    {label}
                                </Link>
                            ))}
                            <button
                                type="button"
                                onClick={() => {
                                    close();
                                    signOut(place);
                                }}
                                className={item}
                            >
                                <LogOutIcon />
                                Sign out
                            </button>
                        </div>
                    )}
                </Panel>
            </div>
        </header>
    );
}

/** A button of the bar and the panel that it opens from the right. */
function Panel({
    title,
    icon,
    children,
}: {
    title: string;
    icon: ReactNode;
    children: (close: () => void) => ReactNode;
}) {
    const [open, setOpen] = useState(false);

    return (
        <Sheet open={open} onOpenChange={setOpen}>
            <SheetTrigger render={<Button variant="ghost" size="icon" aria-label={title} className={iconButton} />}>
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
                                aria-label="Close"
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
