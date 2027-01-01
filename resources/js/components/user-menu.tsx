import { Link, usePage } from '@inertiajs/react';
import { ChevronsUpDownIcon, LogOutIcon, UserIcon } from 'lucide-react';

import { accountLinks, signOut } from '@/lib/account-items';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useTranslate } from '@/lib/translate';
import type { Account, Place } from '@/types/place';

const item = 'focus:bg-foreground/[0.07] dark:focus:bg-foreground/[0.09]';

/** The account menu of the desktop column, which opens above its button. */
export function UserMenu({ place }: { place: Place }) {
    const t = useTranslate();
    const { name, email } = usePage<{ account: Account }>().props.account;

    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={
                    <Button
                        variant="ghost"
                        className="h-9 w-full justify-start gap-[8.5px] border-0 px-2.5 hover:bg-foreground/[0.04] aria-expanded:bg-foreground/[0.07] dark:hover:bg-foreground/[0.04] dark:aria-expanded:bg-foreground/[0.07]"
                    />
                }
            >
                <UserIcon />
                <span className="truncate">{name || email}</span>
                <ChevronsUpDownIcon className="ml-auto text-muted-foreground" />
            </DropdownMenuTrigger>
            {/* It rises from its button, rather than grow from a corner. */}
            <DropdownMenuContent
                side="top"
                className="bg-muted shadow-[0_6px_16px_rgb(0_0_0/0.1)] ring-foreground/14 dark:bg-sidebar dark:shadow-[0_10px_24px_rgb(0_0_0/0.45)] dark:ring-foreground/22 data-closed:slide-out-to-bottom-2 data-open:zoom-in-100 data-closed:zoom-out-100"
            >
                {accountLinks(place).map(({ href, label, Icon }) => (
                    <DropdownMenuItem key={href} render={<Link href={href} />} className={item}>
                        <Icon />
                        {t(label)}
                    </DropdownMenuItem>
                ))}
                <DropdownMenuSeparator className="bg-foreground/14 dark:bg-foreground/22" />
                <DropdownMenuItem onClick={() => signOut(place)} className={item}>
                    <LogOutIcon />
                    {t('Sign out')}
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}
